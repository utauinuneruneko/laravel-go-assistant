import { apiRequest } from '@/api/client';
import type { Workspace } from '@/types/rag';

export interface WorkspaceInput {
    name: string;
    description?: string | null;
}

export async function listWorkspaces(signal?: AbortSignal) {
    const workspaces = await apiRequest<Workspace[] | undefined>('/workspaces', { signal });
    return workspaces ?? [];
}

export function getWorkspace(id: number, signal?: AbortSignal) {
    return apiRequest<Workspace>(`/workspaces/${id}`, { signal });
}

export function createWorkspace(input: WorkspaceInput) {
    return apiRequest<Workspace>('/workspaces', {
        method: 'POST',
        body: JSON.stringify(input),
    });
}

export function updateWorkspace(id: number, input: WorkspaceInput) {
    return apiRequest<Workspace>(`/workspaces/${id}`, {
        method: 'PUT',
        body: JSON.stringify(input),
    });
}

export async function deleteWorkspace(id: number) {
    await apiRequest<void>(`/workspaces/${id}`, { method: 'DELETE' });
}
