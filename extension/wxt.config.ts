import { defineConfig } from 'wxt';

export default defineConfig({
  manifest: {
    name: 'Helium Sync',
    description: 'Sync your Helium profile to a private Git repository.',
    version: '1.1.0',
    permissions: ['nativeMessaging', 'storage', 'notifications', 'alarms'],
    action: {
      default_title: 'Helium Sync',
      default_icon: {
        "16": "icon-idle.png",
        "32": "icon-idle.png",
        "48": "icon-idle.png",
        "128": "icon-idle.png"
      }
    }
  },
});
