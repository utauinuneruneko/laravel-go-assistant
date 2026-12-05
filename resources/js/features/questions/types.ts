import type { AskResult } from '@/types/rag';

export interface QuestionEntry {
    localId: string;
    question: string;
    status: 'loading' | 'success' | 'error';
    result?: AskResult;
    error?: string;
    errorCode?: string;
}
