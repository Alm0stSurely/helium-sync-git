package git

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/stonespren/helium-sync/internal/backend"
	"github.com/stonespren/helium-sync/internal/config"
	"github.com/stonespren/helium-sync/internal/encryption"
)

type GitBackend struct {
	repoDir string
	url     string
	branch  string
	token   string
	syncKey string
}

func New(cfg *config.Config) (*GitBackend, error) {
	if cfg.GitURL == "" {
		return nil, fmt.Errorf("git_url is required for git backend")
	}
	branch := cfg.GitBranch
	if branch == "" {
		branch = "main"
	}
	return &GitBackend{
		repoDir: filepath.Join(config.StateDir(), "repo"),
		url:     cfg.GitURL,
		branch:  branch,
		token:   cfg.GetGitToken(),
		syncKey: cfg.GetSyncKey(),
	}, nil
}

func (g *GitBackend) auth() transport.AuthMethod {
	if g.token != "" {
		return &http.BasicAuth{
			Username: "token",
			Password: g.token,
		}
	}

	// Support SSH Authentication out of the box
	if strings.HasPrefix(g.url, "git@") || strings.HasPrefix(g.url, "ssh://") {
		// Attempt to use SSH Agent
		if auth, err := ssh.NewSSHAgentAuth("git"); err == nil && auth != nil {
			return auth
		}
		
		// Fallback: Try common private key locations
		home, _ := os.UserHomeDir()
		keys := []string{"id_ed25519", "id_rsa", "id_dsa"}
		for _, key := range keys {
			keyPath := filepath.Join(home, ".ssh", key)
			if _, err := os.Stat(keyPath); err == nil {
				auth, err := ssh.NewPublicKeysFromFile("git", keyPath, "")
				if err == nil {
					return auth
				}
			}
		}
	}
	return nil
}

func (g *GitBackend) ensureRepo() (*git.Repository, error) {
	var repo *git.Repository
	var err error

	if _, err = os.Stat(g.repoDir); os.IsNotExist(err) {
		repo, err = git.PlainClone(g.repoDir, false, &git.CloneOptions{
			URL:           g.url,
			ReferenceName: plumbing.NewBranchReferenceName(g.branch),
			Auth:          g.auth(),
		})
		if err != nil {
			if strings.Contains(err.Error(), "remote repository is empty") {
				repo, err = git.PlainInit(g.repoDir, false)
				if err != nil {
					return nil, fmt.Errorf("initializing empty repo: %w", err)
				}
				_, err = repo.CreateRemote(&gitconfig.RemoteConfig{
					Name: "origin",
					URLs: []string{g.url},
				})
				if err != nil {
					return nil, fmt.Errorf("creating remote: %w", err)
				}
			} else {
				return nil, fmt.Errorf("cloning repo: %w", err)
			}
		}
	} else {
		repo, err = git.PlainOpen(g.repoDir)
		if err != nil {
			return nil, fmt.Errorf("opening repo: %w", err)
		}
		w, err := repo.Worktree()
		if err != nil {
			return nil, err
		}
		err = w.Pull(&git.PullOptions{
			RemoteName: "origin",
			Auth:       g.auth(),
		})
		if err != nil && err != git.NoErrAlreadyUpToDate && !strings.Contains(err.Error(), "remote repository is empty") && !strings.Contains(err.Error(), "couldn't find remote ref") {
			return nil, fmt.Errorf("pulling repo: %w", err)
		}
	}

	// Ensure target branch is checked out
	w, err := repo.Worktree()
	if err != nil {
		return nil, err
	}
	
	targetBranch := plumbing.NewBranchReferenceName(g.branch)
	err = w.Checkout(&git.CheckoutOptions{
		Branch: targetBranch,
		Create: false,
	})
	if err != nil {
		// Try to create it
		_ = w.Checkout(&git.CheckoutOptions{
			Branch: targetBranch,
			Create: true,
		})
	}

	return repo, nil
}

func (g *GitBackend) GetManifest(ctx context.Context, profileName string) (*backend.Manifest, error) {
	_, err := g.ensureRepo()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(g.repoDir, profileName, "manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	// Decrypt manifest
	if g.syncKey != "" {
		// Try legacy iterations first (backward compatibility), then default
		decrypted, err := encryption.Decrypt(data, g.syncKey, encryption.LegacyIterations)
		if err != nil {
			decrypted, err = encryption.Decrypt(data, g.syncKey, encryption.DefaultIterations)
		}
		if err != nil {
			return nil, fmt.Errorf("decrypting manifest: %w", err)
		}
		data = decrypted
	}

	var m backend.Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func (g *GitBackend) PutManifest(ctx context.Context, profileName string, manifest *backend.Manifest) error {
	repo, err := g.ensureRepo()
	if err != nil {
		return err
	}
	path := filepath.Join(g.repoDir, profileName, "manifest.json")
	os.MkdirAll(filepath.Dir(path), 0755)

	// Ensure manifest tracks its own encryption iterations
	if manifest.Iterations <= 0 {
		manifest.Iterations = encryption.DefaultIterations
	}

	data, _ := json.MarshalIndent(manifest, "", "  ")

	// Encrypt manifest
	if g.syncKey != "" {
		data, err = encryption.Encrypt(data, g.syncKey, manifest.Iterations)
		if err != nil {
			return fmt.Errorf("encrypting manifest: %w", err)
		}
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return err
	}

	w, err := repo.Worktree()
	if err != nil {
		return err
	}
	_, err = w.Add(profileName)
	if err != nil {
		return fmt.Errorf("git add: %w", err)
	}

	_, err = w.Commit("sync: update profile "+profileName, &git.CommitOptions{
		Author: &object.Signature{Name: "helium-sync", Email: "sync@helium", When: time.Now()},
	})
	if err != nil && err != git.ErrEmptyCommit {
		return fmt.Errorf("git commit: %w", err)
	}

	err = repo.Push(&git.PushOptions{
		Auth:     g.auth(),
		RefSpecs: []gitconfig.RefSpec{gitconfig.RefSpec(fmt.Sprintf("refs/heads/%s:refs/heads/%s", g.branch, g.branch))},
	})
	if err != nil && err != git.NoErrAlreadyUpToDate {
		return fmt.Errorf("git push: %w", err)
	}
	return nil
}

func (g *GitBackend) UploadFile(ctx context.Context, profileName, relPath, localPath string, iterations int) error {
	repoPath := filepath.Join(g.repoDir, profileName, "files", relPath)
	os.MkdirAll(filepath.Dir(repoPath), 0755)

	data, err := os.ReadFile(localPath)
	if err != nil {
		return err
	}

	// Encrypt file
	if g.syncKey != "" {
		if iterations <= 0 {
			iterations = encryption.DefaultIterations
		}
		data, err = encryption.Encrypt(data, g.syncKey, iterations)
		if err != nil {
			return fmt.Errorf("encrypting %s: %w", relPath, err)
		}
	}

	return os.WriteFile(repoPath, data, 0644)
}

func (g *GitBackend) DownloadFile(ctx context.Context, profileName, relPath, localPath string, iterations int) error {
	_, err := g.ensureRepo()
	if err != nil {
		return err
	}
	repoPath := filepath.Join(g.repoDir, profileName, "files", relPath)
	
	data, err := os.ReadFile(repoPath)
	if err != nil {
		return err
	}

	// Decrypt file
	if g.syncKey != "" {
		if iterations <= 0 {
			iterations = encryption.LegacyIterations
		}
		data, err = encryption.Decrypt(data, g.syncKey, iterations)
		if err != nil {
			return fmt.Errorf("decrypting %s: %w", relPath, err)
		}
	}

	os.MkdirAll(filepath.Dir(localPath), 0755)
	
	tmpPath := localPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("writing temp file: %w", err)
	}
	
	if err := os.Rename(tmpPath, localPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("renaming to destination: %w", err)
	}
	
	return nil
}

func (g *GitBackend) DeleteFile(ctx context.Context, profileName, relPath string) error {
	repoPath := filepath.Join(g.repoDir, profileName, "files", relPath)
	if err := os.Remove(repoPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (g *GitBackend) ListRemoteProfiles(ctx context.Context) ([]string, error) {
	_, err := g.ensureRepo()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(g.repoDir)
	if err != nil {
		return nil, err
	}
	var profiles []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			manifestPath := filepath.Join(g.repoDir, entry.Name(), "manifest.json")
			if _, err := os.Stat(manifestPath); err == nil {
				profiles = append(profiles, entry.Name())
			}
		}
	}
	return profiles, nil
}
