import Alert from '@/components/ui/Alert';
import EmptyState from '@/components/ui/EmptyState';
import Loading from '@/components/ui/Loading';
import FileList from '@/features/files/FileList';
import FileUploadZone from '@/features/files/FileUploadZone';
import type { useFiles } from '@/features/files/useFiles';

type FileManager = ReturnType<typeof useFiles>;

export default function FilesPanel({ manager }: { manager: FileManager }) {
    const taskLabels = {
        waiting: '等待上传',
        uploading: '上传中',
        success: '上传完成',
        error: '上传失败',
    };

    return (
        <div className="space-y-6 pt-6">
            <FileUploadZone onFiles={(files) => void manager.upload(files)} />

            {manager.uploadTasks.length > 0 && (
                <div className="space-y-2 rounded-xl border border-slate-200 bg-white p-4">
                    <h3 className="mb-3 text-sm font-semibold">本次上传</h3>
                    {manager.uploadTasks.map((task) => (
                        <div
                            key={task.localId}
                            className="flex items-start justify-between gap-4 border-t border-slate-100 py-2 first:border-0 text-xs"
                        >
                            <div className="min-w-0">
                                <p className="break-all font-medium text-slate-700">{task.file.name}</p>
                                {task.error && <p className="mt-1 text-red-600">{task.error}</p>}
                            </div>
                            <div className="flex shrink-0 items-center gap-3">
                                <span className={task.status === 'error' ? 'text-red-600' : 'text-slate-500'}>
                                    {taskLabels[task.status]}
                                </span>
                                {(task.status === 'error' || task.status === 'success') && (
                                    <button
                                        type="button"
                                        className="text-slate-400 hover:text-slate-700"
                                        onClick={() => manager.clearUploadTask(task.localId)}
                                    >
                                        移除
                                    </button>
                                )}
                            </div>
                        </div>
                    ))}
                </div>
            )}

            <div className="flex items-center justify-between">
                <h2 className="text-base font-semibold">文件列表</h2>
                <button
                    type="button"
                    className="text-sm text-blue-600 hover:text-blue-800 disabled:text-slate-400"
                    disabled={manager.refreshing}
                    onClick={() => void manager.refresh(true)}
                >
                    {manager.refreshing ? '刷新中…' : '刷新'}
                </button>
            </div>

            {manager.loadError && <Alert>{manager.loadError}</Alert>}
            {manager.loading ? (
                <Loading label="正在加载文件…" />
            ) : manager.files.length === 0 ? (
                <EmptyState title="还没有文件" description="上传文本文件后，系统会自动切片并生成索引。" />
            ) : (
                <FileList files={manager.files} onDelete={manager.remove} onReindex={manager.reindex} />
            )}
        </div>
    );
}
