export interface Workspace {
    id: number;
    name: string;
    description?: string;
    created_at: string;
    updated_at: string;
}

export type EmbeddingStatus = 'pending' | 'processing' | 'done' | 'failed' | 'unknown';

export interface RagFile {
    id: number;
    workspace_id: number;
    filename: string;
    size: number;
    mime_type: string | null;
    chunk_count?: number;
    embedding_status: EmbeddingStatus;
    embedding_version: number;
    embedding_model?: string;
    last_embedded_at?: string;
    embedding_error?: string;
    created_at: string;
    updated_at: string;
}

export interface Citation {
    file_id: number;
    chunk_id: number;
    filename: string;
    chunk_index: number;
    snippet: string;
    score: number;
}

export interface AskResult {
    question: string;
    answer: string;
    citations: Citation[];
}

export interface ReindexResult {
    file_id: number;
    enqueued: boolean;
    embedding_status: 'pending';
}
