export default defineBackground(() => {
  console.log('Helium Sync Background Script Initialized');

  const setStatus = (status: 'idle' | 'syncing' | 'error' | 'success') => {
    try {
      let iconPath = 'icon-idle.png';
      switch (status) {
        case 'syncing':
          iconPath = 'icon-syncing.png';
          browser.action.setBadgeText({ text: '...' });
          browser.action.setBadgeBackgroundColor({ color: '#007bff' });
          break;
        case 'error':
          iconPath = 'icon-error.png';
          browser.action.setBadgeText({ text: '!' });
          browser.action.setBadgeBackgroundColor({ color: '#dc3545' });
          break;
        case 'success':
          iconPath = 'icon-success.png';
          browser.action.setBadgeText({ text: 'OK' });
          browser.action.setBadgeBackgroundColor({ color: '#28a745' });
          setTimeout(() => setStatus('idle'), 5000);
          break;
        default:
          browser.action.setBadgeText({ text: '' });
      }
      browser.action.setIcon({ path: iconPath });
    } catch (e) {
      console.error('Failed to set status icon:', e);
    }
  };

  const performSync = () => {
    setStatus('syncing');
    const port = browser.runtime.connectNative('com.stonespren.heliumsync');
    
    port.onMessage.addListener((response) => {
      browser.runtime.sendMessage({ type: 'SYNC_PROGRESS', data: response }).catch(() => {
        // Popup might be closed, ignore
      });
      
      if (response.status === 'SUCCESS') {
        setStatus('success');
        port.disconnect();
      }
      if (response.status === 'ERROR') {
        setStatus('error');
        port.disconnect();
      }
    });

    port.onDisconnect.addListener(() => {
      if (browser.runtime.lastError) {
        const errMsg = browser.runtime.lastError.message;
        console.error('Native Host Error:', errMsg);
        browser.runtime.sendMessage({ 
          type: 'SYNC_PROGRESS', 
          data: { status: 'ERROR', message: `Host disconnected: ${errMsg}` } 
        }).catch(() => {});
        setStatus('error');
      }
    });

    port.postMessage({ command: 'sync' });
  };

  // Handle messages from popup
  browser.runtime.onMessage.addListener((message) => {
    if (message.type === 'SYNC_NOW') {
      performSync();
    }
    if (message.type === 'EDIT_CONFIG') {
      const port = browser.runtime.connectNative('com.stonespren.heliumsync');
      port.postMessage({ command: 'edit-config' });
      // Short-lived connection for editing config
      setTimeout(() => port.disconnect(), 1000);
    }
    if (message.type === 'UPDATE_ALARM') {
      setupAlarm(message.minutes);
    }
  });

  // Setup periodic sync
  const setupAlarm = async (minutes?: number) => {
    try {
      const storage = await browser.storage.local.get('syncInterval');
      const mins = minutes || storage.syncInterval || 15;
      await browser.alarms.clearAll();
      browser.alarms.create('periodic-sync', { periodInMinutes: Number(mins) });
      console.log(`Sync alarm set for every ${mins} minutes`);
    } catch (e) {
      console.error('Failed to setup alarm:', e);
    }
  };

  browser.alarms.onAlarm.addListener((alarm) => {
    if (alarm.name === 'periodic-sync') {
      performSync();
    }
  });

  setupAlarm();
  setStatus('idle');
});
