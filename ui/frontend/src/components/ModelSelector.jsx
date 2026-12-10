import React, { useEffect, useState } from 'react';
import { Download, Check, Loader2 } from 'lucide-react';
import { useChatStore } from '../stores/chatStore';
import { ListModels, ListCatalog, PullModel, LoadModelOnly } from '../wailsjs/go/backend/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

export default function ModelSelector() {
  const { models, setModels, selectedModel, setSelectedModel } = useChatStore();
  const [catalog, setCatalog] = useState([]);
  const [loading, setLoading] = useState(false);
  const [loadedId, setLoadedId] = useState(null);
  const [pullingId, setPullingId] = useState(null);
  const [pullProgress, setPullProgress] = useState(0);
  const [error, setError] = useState(null);

  useEffect(() => {
    const refreshModelsAndCatalog = async (preferModel) => {
      try {
        const [list, cat] = await Promise.all([
          ListModels(),
          ListCatalog().catch(() => []),
        ]);
        setModels(list || []);
        setCatalog(cat || []);
        if (preferModel) {
          setSelectedModel(preferModel);
        } else if (list && list.length > 0 && !useChatStore.getState().selectedModel) {
          setSelectedModel(list[0].id);
        }
      } catch (e) {
        console.error(e);
        setError('Failed to fetch models.');
      }
    };

    refreshModelsAndCatalog();

    const cancelLoaded = EventsOn('model_loaded', (id) => {
      setLoading(false);
      setError(null);
      setLoadedId(id);
    });

    const cancelError = EventsOn('model_load_error', (err) => {
      setLoading(false);
      setError('Load failed: ' + err);
    });

    const cancelProgress = EventsOn('download_progress', (status) => {
      if (!status) return;
      setPullProgress(Math.round(status.progress || 0));
      if (status.is_completed) {
        setPullingId(null);
        setPullProgress(100);
        refreshModelsAndCatalog(status.model_name);
      }
    });

    const cancelDownloadErr = EventsOn('download_error', (err) => {
      setPullingId(null);
      setError('Pull failed: ' + err);
    });

    const cancelUpdated = EventsOn('models_updated', (filename) => {
      refreshModelsAndCatalog(filename);
    });

    return () => {
      cancelLoaded?.();
      cancelError?.();
      cancelProgress?.();
      cancelDownloadErr?.();
      cancelUpdated?.();
    };
  }, [setModels, setSelectedModel]);

  const handleLoad = async () => {
    if (!selectedModel) return;
    setError(null);
    setLoading(true);
    await LoadModelOnly(selectedModel);
  };

  const handlePull = async (item) => {
    if (pullingId) return;
    setError(null);
    setPullingId(item.id);
    setPullProgress(0);
    await PullModel(item.id);
  };

  return (
    <div className="p-4 border-b border-gray-700 bg-surface space-y-3">
      <div>
        <label className="block text-xs text-gray-400 mb-1 uppercase font-bold">
          Model
        </label>

        <div className="flex flex-col gap-2">
          <select
            className="w-full bg-background text-white p-2 rounded border border-gray-600 focus:border-primary outline-none text-sm text-ellipsis overflow-hidden"
            value={selectedModel || ''}
            onChange={(e) => {
              setSelectedModel(e.target.value);
              setLoadedId(null);
              setError(null);
            }}
            title={selectedModel}
          >
            {models.length === 0 && <option>No models found</option>}
            {models.map((m) => (
              <option key={m.id} value={m.id}>
                {m.name}
              </option>
            ))}
          </select>

          <button
            onClick={handleLoad}
            disabled={loading || !selectedModel || loadedId === selectedModel}
            className={`w-full py-2 px-3 rounded font-bold text-sm transition-colors flex items-center justify-center gap-2 ${
              loadedId === selectedModel
                ? 'bg-gray-600 text-green-400 cursor-default'
                : 'bg-primary hover:bg-green-600 disabled:opacity-50 text-white'
            }`}
          >
            {loading ? (
              <Loader2 size={15} className="animate-spin" />
            ) : loadedId === selectedModel ? (
              <>
                <Check size={15} />
                <span>Loaded</span>
              </>
            ) : (
              'Load Model'
            )}
          </button>
        </div>
      </div>

      {catalog.length > 0 && (
        <div className="pt-2 border-t border-gray-700/70 space-y-2">
          <span className="block text-[11px] text-gray-400 uppercase font-bold">
            Available to Pull
          </span>
          {catalog.map((item) => {
            const isPulling = pullingId === item.id;
            const isInstalled =
              item.installed || models.some((m) => m.id === item.filename || m.filename === item.filename);

            return (
              <div
                key={item.id}
                className="p-2 rounded bg-background border border-gray-700 text-xs space-y-1.5"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="font-medium text-gray-200 truncate" title={item.id}>
                    {item.name}
                  </span>
                  {item.is_default && (
                    <span className="text-[10px] px-1.5 py-0.5 rounded bg-primary/20 text-primary font-semibold shrink-0">
                      Default
                    </span>
                  )}
                </div>
                <div className="text-[11px] text-gray-500 truncate" title={item.repo_url}>
                  {item.id}
                </div>

                {isPulling ? (
                  <div className="space-y-1">
                    <div className="w-full h-1.5 bg-gray-700 rounded overflow-hidden">
                      <div
                        className="h-full bg-primary transition-all duration-150"
                        style={{ width: `${Math.min(100, pullProgress)}%` }}
                      />
                    </div>
                    <div className="text-[11px] text-gray-400">Downloading {pullProgress}%</div>
                  </div>
                ) : isInstalled ? (
                  <div className="flex items-center gap-1 text-[11px] text-green-400 font-medium">
                    <Check size={12} />
                    <span>Installed in models folder</span>
                  </div>
                ) : (
                  <button
                    onClick={() => handlePull(item)}
                    disabled={Boolean(pullingId)}
                    className="w-full py-1.5 px-2 rounded bg-gray-700 hover:bg-primary text-white font-medium flex items-center justify-center gap-1.5 disabled:opacity-50 transition-colors"
                  >
                    <Download size={12} />
                    <span>Pull Model</span>
                  </button>
                )}
              </div>
            );
          })}
        </div>
      )}

      {error && <p className="text-xs text-red-400 mt-1">{error}</p>}
    </div>
  );
}