import { browser } from 'wxt/browser';

const mainView = document.getElementById('main-view') as HTMLDivElement;
const settingsView = document.getElementById('settings-view') as HTMLDivElement;
const goSettingsBtn = document.getElementById('go-settings') as HTMLButtonElement;
const goMainBtn = document.getElementById('go-main') as HTMLButtonElement;

const syncBtn = document.getElementById('sync-btn') as HTMLButtonElement;
const editConfigBtn = document.getElementById('edit-config-btn') as HTMLButtonElement;
const statusDiv = document.getElementById('status') as HTMLDivElement;

const syncIntervalInput = document.getElementById('sync-interval') as HTMLInputElement;
const saveSettingsBtn = document.getElementById('save-settings') as HTMLButtonElement;
const saveStatusDiv = document.getElementById('save-status') as HTMLDivElement;

// Navigation
goSettingsBtn?.addEventListener('click', () => {
  mainView?.classList.remove('active');
  settingsView?.classList.add('active');
  loadSettings();
});

goMainBtn?.addEventListener('click', () => {
  settingsView?.classList.remove('active');
  mainView?.classList.add('active');
});

// Sync Logic
syncBtn?.addEventListener('click', () => {
  if (statusDiv) {
    statusDiv.textContent = 'Initializing...';
    statusDiv.style.color = '#666';
  }
  if (syncBtn) syncBtn.disabled = true;
  browser.runtime.sendMessage({ type: 'SYNC_NOW' }).catch(err => {
    console.error('Failed to send SYNC_NOW:', err);
  });
});

editConfigBtn?.addEventListener('click', () => {
  browser.runtime.sendMessage({ type: 'EDIT_CONFIG' }).catch(err => {
    console.error('Failed to send EDIT_CONFIG:', err);
  });
});

// Settings Logic
async function loadSettings() {
  try {
    const settings = await browser.storage.local.get('syncInterval');
    if (settings.syncInterval && syncIntervalInput) {
      syncIntervalInput.value = settings.syncInterval;
    }
  } catch (err) {
    console.error('Failed to load settings:', err);
  }
}

saveSettingsBtn?.addEventListener('click', async () => {
  if (!syncIntervalInput || !saveStatusDiv) return;
  
  const interval = parseInt(syncIntervalInput.value);
  if (isNaN(interval) || interval < 1) {
    saveStatusDiv.textContent = 'Error: Frequency must be at least 1 minute.';
    return;
  }
  
  try {
    await browser.storage.local.set({ syncInterval: interval });
    browser.runtime.sendMessage({ type: 'UPDATE_ALARM', minutes: interval });
    saveStatusDiv.textContent = 'Settings saved and applied!';
    setTimeout(() => { if (saveStatusDiv) saveStatusDiv.textContent = ''; }, 3000);
  } catch (err) {
    saveStatusDiv.textContent = 'Failed to save settings.';
  }
});

// Status Updates from Background
browser.runtime.onMessage.addListener((message) => {
  if (!message || message.type !== 'SYNC_PROGRESS') return;
  
  const { data } = message;
  if (!data || !statusDiv || !syncBtn) return;
  
  if (data.status === 'SUCCESS') {
    syncBtn.disabled = false;
    statusDiv.style.color = '#28a745';
    statusDiv.textContent = '✅ ' + (data.message || 'Sync complete!');
  } else if (data.status === 'ERROR') {
    syncBtn.disabled = false;
    statusDiv.style.color = '#dc3545';
    statusDiv.textContent = '❌ ' + (data.message || 'Error occurred');
  } else {
    // Show real-time progress from the Go engine logs
    statusDiv.style.color = data.level === 'error' ? '#dc3545' : '#666';
    statusDiv.textContent = (data.level === 'error' ? '❌ ' : '→ ') + (data.message || 'Syncing...');
  }
});
