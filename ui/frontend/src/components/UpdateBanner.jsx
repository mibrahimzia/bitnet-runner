import React, { useEffect, useState } from 'react';
import { RefreshCw, Download, CheckCircle2, AlertCircle } from 'lucide-react';
import { GetVersion, CheckForUpdates, ApplyUpdate } from '../wailsjs/go/backend/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

export default function UpdateBanner() {
  const [version, setVersion] = useState('');
  const [checking, setChecking] = useState(false);
  const [updating, setUpdating] = useState(false);
  const [progress, setProgress] = useState(null);
  const [updateInfo, setUpdateInfo] = useState(null);
  const [statusMessage, setStatusMessage] = useState('');
  const [error, setError] = useState(null);

  useEffect(() => {
    let active = true;

    const init = async () => {
      try {
        const current = await GetVersion();
        if (active && current) setVersion(current);
      } catch (err) {
        console.error('Failed to read app version:', err);
      }

      try {
        const info = await CheckForUpdates();
        if (active && info) {
          setUpdateInfo(info);
        }
      } catch {
        // Silent background check failure on offline environments
      }
    };

    init();

    const cancelProgress = EventsOn('update_progress', (data) => {
      if (!active) return;
      setProgress(data);
    });

    const cancelError = EventsOn('update_error', (err) => {
      if (!active) return;
      setUpdating(false);
      setError(String(err));
    });

    return () => {
      active = false;
      cancelProgress?.();
      cancelError?.();
    };
  }, []);

  const handleCheck = async () => {
    if (checking || updating) return;
    setChecking(true);
    setError(null);
    setStatusMessage('');
    try {
      const info = await CheckForUpdates();
      setUpdateInfo(info);
      if (!info?.updateAvailable) {
        setStatusMessage('Up to date');
      }
    } catch (err) {
      setError(err?.message || String(err) || 'Failed to check updates');
    } finally {
      setChecking(false);
    }
  };

  const handleUpdate = async () => {
    if (updating) return;
    setUpdating(true);
    setError(null);
    setStatusMessage('Downloading update...');
    try {
      await ApplyUpdate();
    } catch (err) {
      setUpdating(false);
      setError(err?.message || String(err) || 'Update failed');
    }
  };

  return (
    <div className="p-3 border-t border-gray-700 bg-surface text-xs space-y-2">
      <div className="flex items-center justify-between text-gray-400">
        <span>Version {version ? `v${version}` : '...'}</span>
        <button
          onClick={handleCheck}
          disabled={checking || updating}
          className="flex items-center gap-1 text-gray-400 hover:text-white disabled:opacity-50 transition-colors"
          title="Check for updates"
        >
          <RefreshCw size={12} className={checking ? 'animate-spin' : ''} />
          <span>{checking ? 'Checking' : 'Check'}</span>
        </button>
      </div>

      {updateInfo?.updateAvailable && (
        <div className="p-2 rounded bg-background border border-primary/40 space-y-2">
          <div className="flex items-center justify-between text-gray-200 font-medium">
            <span>Update v{updateInfo.latestVersion} ready</span>
          </div>
          {updating && progress && (
            <div className="space-y-1">
              <div className="w-full h-1.5 bg-gray-700 rounded overflow-hidden">
                <div
                  className="h-full bg-primary transition-all duration-150"
                  style={{ width: `${Math.min(100, Math.round(progress.progress || 0))}%` }}
                />
              </div>
              <p className="text-[11px] text-gray-400">
                {progress.message || 'Downloading...'}
              </p>
            </div>
          )}
          <button
            onClick={handleUpdate}
            disabled={updating}
            className="w-full py-1.5 px-2 rounded bg-primary hover:bg-green-600 disabled:opacity-50 text-white font-semibold flex items-center justify-center gap-1.5 transition-colors"
          >
            <Download size={13} />
            <span>{updating ? 'Updating...' : 'Update & Relaunch'}</span>
          </button>
        </div>
      )}

      {!updateInfo?.updateAvailable && statusMessage && (
        <div className="flex items-center gap-1.5 text-green-400">
          <CheckCircle2 size={12} />
          <span>{statusMessage}</span>
        </div>
      )}

      {error && (
        <div className="flex items-start gap-1.5 text-red-400">
          <AlertCircle size={12} className="mt-0.5 shrink-0" />
          <span className="break-words">{error}</span>
        </div>
      )}
    </div>
  );
}
