import { apiRequest } from '@/api/client';
import type { RagFile, ReindexResult } from '@/types/rag';

export async function listFiles(workspaceId: number, signal?: AbortSignal) {
    const files = await apiRequest<RagFile[] | undefined>(`/workspaces/${workspaceId}/files`, { signal });
    return files ?? [];
}

export function uploadFile(workspaceId: number, file: File, signal?: AbortSignal) {
    const body = new FormData();
    body.append('file', file);

    return apiRequest<RagFile>(`/workspaces/${workspaceId}/files`, {
        method: 'POST',
        body,
        signal,
    });
}

export async function deleteFile(fileId: number) {
    await apiRequest<void>(`/files/${fileId}`, { method: 'DELETE' });
}

export function reindexFile(fileId: number) {
    return apiRequest<ReindexResult>(`/files/${fileId}/reindex`, { method: 'POST' });
}
