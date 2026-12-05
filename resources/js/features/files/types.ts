export interface UploadTask {
    localId: string;
    file: File;
    status: 'waiting' | 'uploading' | 'success' | 'error';
    error?: string;
}
