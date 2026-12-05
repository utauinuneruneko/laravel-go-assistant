import { useState } from 'react';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Dialog from '@/components/ui/Dialog';
import { errorMessage, formatDateTime, formatFileSize } from '@/lib/format';
import type { RagFile } from '@/types/rag';
import FileStatusBadge from './FileStatusBadge';

interface FileListProps {
    files: RagFile[];
    onDelete: (file: RagFile) => Promise<void>;
    onReindex: (file: RagFile) => Promise<void>;
}

export default function FileList({ files, onDelete, onReindex }: FileListProps) {
    const [deleting, setDeleting] = useState<RagFile | null>(null);
    const [busyId, setBusyId] = useState<number | null>(null);
    const [error, setError] = useState('');

    async function remove() {
        if (!deleting) return;
        setBusyId(deleting.id);
        setError('');
        try {
            await onDelete(deleting);
            setDeleting(null);
        } catch (reason) {
            setError(errorMessage(reason));
        } finally {
            setBusyId(null);
        }
    }

    async function reindex(file: RagFile) {
        setBusyId(file.id);
        setError('');
        try {
            await onReindex(file);
        } catch (reason) {
            setError(errorMessage(reason));
        } finally {
            setBusyId(null);
        }
    }

    return (
        <div className="space-y-3">
            {error && <Alert>{error}</Alert>}
            {files.map((file) => {
                const active = file.embedding_status === 'pending' || file.embedding_status === 'processing';
                return (
                    <article key={file.id} className="rounded-xl border border-slate-200 bg-white p-4">
                        <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
                            <div className="min-w-0 flex-1">
                                <div className="flex flex-wrap items-center gap-3">
                                    <h3 className="break-all text-sm font-semibold text-slate-900">{file.filename}</h3>
                                    <FileStatusBadge status={file.embedding_status} />
                                </div>
                                <p className="mt-2 text-xs text-slate-500">
                                    {formatFileSize(file.size)} · {file.chunk_count ?? 0} 个文本块 · 更新于{' '}
                                    {formatDateTime(file.updated_at)}
                                </p>
                            </div>
                            <div className="flex shrink-0 gap-2">
                                <Button
                                    type="button"
                                    variant="secondary"
                                    className="px-3 py-1.5"
                                    disabled={active || busyId !== null}
                                    loading={busyId === file.id && !deleting}
                                    onClick={() => void reindex(file)}
                                >
                                    重新索引
                                </Button>
                                <Button
                                    type="button"
                                    variant="ghost"
                                    className="px-3 py-1.5 text-red-600 hover:bg-red-50"
                                    disabled={busyId !== null}
                                    onClick={() => setDeleting(file)}
                                >
                                    删除
                                </Button>
                            </div>
                        </div>
                        {file.embedding_error && (
                            <details className="mt-3 rounded-lg bg-red-50 px-3 py-2 text-xs text-red-700">
                                <summary className="cursor-pointer font-medium">查看索引错误</summary>
                                <pre className="mt-2 break-words whitespace-pre-wrap font-sans">
                                    {file.embedding_error}
                                </pre>
                            </details>
                        )}
                    </article>
                );
            })}

            <Dialog open={deleting !== null} title="删除文件" onClose={() => setDeleting(null)}>
                <div className="space-y-5">
                    <p className="text-sm leading-6 text-slate-600">
                        确定删除“<strong className="text-slate-900">{deleting?.filename}</strong>”及其索引吗？
                    </p>
                    {deleting?.embedding_status === 'processing' && (
                        <Alert>该文件正在索引，删除后相关后台任务可能因文件不存在而终止。</Alert>
                    )}
                    <div className="flex justify-end gap-3">
                        <Button type="button" variant="secondary" onClick={() => setDeleting(null)}>
                            取消
                        </Button>
                        <Button
                            type="button"
                            variant="danger"
                            loading={busyId === deleting?.id}
                            onClick={() => void remove()}
                        >
                            删除
                        </Button>
                    </div>
                </div>
            </Dialog>
        </div>
    );
}
