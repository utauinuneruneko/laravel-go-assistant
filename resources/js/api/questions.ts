import { apiRequest } from '@/api/client';
import type { AskResult } from '@/types/rag';

export function askQuestion(workspaceId: number, question: string, topK = 5, signal?: AbortSignal) {
    return apiRequest<AskResult>(`/workspaces/${workspaceId}/ask`, {
        method: 'POST',
        body: JSON.stringify({ question, top_k: topK }),
        signal,
    });
}
