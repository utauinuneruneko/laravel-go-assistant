import { useCallback, useEffect, useRef, useState } from 'react';
import { deleteFile, listFiles, reindexFile, uploadFile } from '@/api/files';
import { fileValidationError } from '@/features/files/constants';
import type { UploadTask } from '@/features/files/types';
import { errorMessage } from '@/lib/format';
import type { RagFile } from '@/types/rag';

export function useFiles(workspaceId: number, onToast: (message: string) => void) {
    const [files, setFiles] = useState<RagFile[]>([]);
    const [uploadTasks, setUploadTasks] = useState<UploadTask[]>([]);
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [loadError, setLoadError] = useState('');
    const requestRef = useRef<AbortController | null>(null);
    const localIdRef = useRef(0);

    const refresh = useCallback(
        async (silent = false) => {
            if (requestRef.current) return;
            const controller = new AbortController();
            requestRef.current = controller;
            if (silent) setRefreshing(true);
            else setLoading(true);
            setLoadError('');

            try {
                setFiles(await listFiles(workspaceId, controller.signal));
            } catch (reason) {
                if (reason instanceof DOMException && reason.name === 'AbortError') return;
                setLoadError(errorMessage(reason));
            } finally {
                if (requestRef.current === controller) requestRef.current = null;
                if (!controller.signal.aborted) {
                    setLoading(false);
                    setRefreshing(false);
                }
            }
        },
        [workspaceId],
    );

    useEffect(() => {
        setFiles([]);
        setUploadTasks([]);
        setLoading(true);
        void refresh();
        return () => {
            requestRef.current?.abort();
            requestRef.current = null;
        };
    }, [refresh]);

    const hasActiveFiles = files.some(
        (file) => file.embedding_status === 'pending' || file.embedding_status === 'processing',
    );
    useEffect(() => {
        if (!hasActiveFiles) return;
        const timer = window.setInterval(() => void refresh(true), 3000);
        return () => window.clearInterval(timer);
    }, [hasActiveFiles, refresh]);

    function updateTask(localId: string, update: Partial<UploadTask>) {
        setUploadTasks((current) => current.map((task) => (task.localId === localId ? { ...task, ...update } : task)));
    }

    async function upload(selected: FileList | File[]) {
        const tasks = Array.from(selected).map((file): UploadTask => {
            localIdRef.current += 1;
            const validationError = fileValidationError(file);
            return {
                localId: `${Date.now()}-${localIdRef.current}`,
                file,
                status: validationError ? 'error' : 'waiting',
                ...(validationError ? { error: validationError } : {}),
            };
        });
        setUploadTasks((current) => [...tasks, ...current]);

        let succeeded = 0;
        for (const task of tasks) {
            if (task.status === 'error') continue;
            updateTask(task.localId, { status: 'uploading' });
            try {
                const saved = await uploadFile(workspaceId, task.file);
                succeeded += 1;
                updateTask(task.localId, { status: 'success' });
                setFiles((current) => {
                    const exists = current.some((file) => file.id === saved.id);
                    return exists ? current.map((file) => (file.id === saved.id ? saved : file)) : [saved, ...current];
                });
            } catch (reason) {
                updateTask(task.localId, { status: 'error', error: errorMessage(reason) });
            }
        }

        if (succeeded > 0) onToast(`${succeeded} 个文件已上传，索引状态将自动刷新`);
        if (succeeded > 0) await refresh(true);
    }

    async function remove(file: RagFile) {
        await deleteFile(file.id);
        setFiles((current) => current.filter((item) => item.id !== file.id));
        onToast('文件已删除');
    }

    async function reindex(file: RagFile) {
        const result = await reindexFile(file.id);
        setFiles((current) =>
            current.map((item) =>
                item.id === file.id
                    ? {
                          ...item,
                          chunk_count: 0,
                          embedding_status: 'pending',
                          embedding_error: undefined,
                          last_embedded_at: undefined,
                      }
                    : item,
            ),
        );
        onToast(result.enqueued ? '重新索引任务已进入队列' : '状态已重置，但任务未能进入队列，请稍后重试');
    }

    return {
        files,
        uploadTasks,
        loading,
        refreshing,
        loadError,
        refresh,
        upload,
        remove,
        reindex,
        clearUploadTask(localId: string) {
            setUploadTasks((current) => current.filter((task) => task.localId !== localId));
        },
    };
}
