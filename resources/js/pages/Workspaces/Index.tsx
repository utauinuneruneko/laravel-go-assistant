import { Head } from '@inertiajs/react';
import { useCallback, useEffect, useState } from 'react';
import { listWorkspaces } from '@/api/workspaces';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import EmptyState from '@/components/ui/EmptyState';
import Loading from '@/components/ui/Loading';
import Toast from '@/components/ui/Toast';
import DeleteWorkspaceDialog from '@/features/workspaces/DeleteWorkspaceDialog';
import WorkspaceFormDialog from '@/features/workspaces/WorkspaceFormDialog';
import WorkspaceList from '@/features/workspaces/WorkspaceList';
import AppLayout from '@/layouts/AppLayout';
import { errorMessage } from '@/lib/format';
import type { Workspace } from '@/types/rag';

export default function Index() {
    const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const [formOpen, setFormOpen] = useState(false);
    const [editing, setEditing] = useState<Workspace | null>(null);
    const [deleting, setDeleting] = useState<Workspace | null>(null);
    const [toast, setToast] = useState('');

    const load = useCallback(async (signal?: AbortSignal) => {
        setLoading(true);
        setError('');
        try {
            setWorkspaces(await listWorkspaces(signal));
        } catch (reason) {
            if (reason instanceof DOMException && reason.name === 'AbortError') return;
            setError(errorMessage(reason));
        } finally {
            if (!signal?.aborted) setLoading(false);
        }
    }, []);

    useEffect(() => {
        const controller = new AbortController();
        void load(controller.signal);
        return () => controller.abort();
    }, [load]);

    function openCreate() {
        setEditing(null);
        setFormOpen(true);
    }

    return (
        <AppLayout>
            <Head title="工作区" />
            <div className="mb-8 flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
                <div>
                    <h1 className="text-2xl font-bold tracking-tight">工作区</h1>
                    <p className="mt-2 text-sm text-slate-500">管理文档集合，并基于已完成索引的内容进行问答。</p>
                </div>
                <Button type="button" onClick={openCreate}>
                    新建工作区
                </Button>
            </div>

            {error && (
                <div className="mb-6">
                    <Alert>
                        <div className="flex items-center justify-between gap-4">
                            <span>{error}</span>
                            <button type="button" className="font-medium underline" onClick={() => void load()}>
                                重试
                            </button>
                        </div>
                    </Alert>
                </div>
            )}

            {loading ? (
                <Loading label="正在加载工作区…" />
            ) : workspaces.length === 0 && !error ? (
                <EmptyState
                    title="还没有工作区"
                    description="先创建一个工作区，再上传文本文件并等待索引完成。"
                    action={
                        <Button type="button" onClick={openCreate}>
                            创建第一个工作区
                        </Button>
                    }
                />
            ) : (
                <WorkspaceList
                    workspaces={workspaces}
                    onEdit={(workspace) => {
                        setEditing(workspace);
                        setFormOpen(true);
                    }}
                    onDelete={setDeleting}
                />
            )}

            <WorkspaceFormDialog
                open={formOpen}
                workspace={editing}
                onClose={() => setFormOpen(false)}
                onSaved={(saved) => {
                    setWorkspaces((current) =>
                        editing ? current.map((item) => (item.id === saved.id ? saved : item)) : [saved, ...current],
                    );
                    setFormOpen(false);
                    setToast(editing ? '工作区已更新' : '工作区已创建');
                }}
            />
            <DeleteWorkspaceDialog
                workspace={deleting}
                onClose={() => setDeleting(null)}
                onDeleted={(deleted) => {
                    setWorkspaces((current) => current.filter((item) => item.id !== deleted.id));
                    setDeleting(null);
                    setToast('工作区已删除');
                }}
            />
            {toast && <Toast message={toast} onClose={() => setToast('')} />}
        </AppLayout>
    );
}
