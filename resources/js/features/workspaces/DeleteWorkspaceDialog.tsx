import { useEffect, useState } from 'react';
import { deleteWorkspace } from '@/api/workspaces';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Dialog from '@/components/ui/Dialog';
import { errorMessage } from '@/lib/format';
import type { Workspace } from '@/types/rag';

interface DeleteWorkspaceDialogProps {
    workspace: Workspace | null;
    onClose: () => void;
    onDeleted: (workspace: Workspace) => void;
}

export default function DeleteWorkspaceDialog({ workspace, onClose, onDeleted }: DeleteWorkspaceDialogProps) {
    const [submitting, setSubmitting] = useState(false);
    const [error, setError] = useState('');

    useEffect(() => setError(''), [workspace]);

    async function remove() {
        if (!workspace) return;
        setSubmitting(true);
        setError('');
        try {
            await deleteWorkspace(workspace.id);
            onDeleted(workspace);
        } catch (reason) {
            setError(errorMessage(reason));
        } finally {
            setSubmitting(false);
        }
    }

    return (
        <Dialog open={workspace !== null} title="删除工作区" onClose={onClose}>
            <div className="space-y-5">
                {error && <Alert>{error}</Alert>}
                <p className="text-sm leading-6 text-slate-600">
                    确定删除“<strong className="text-slate-900">{workspace?.name}</strong>”吗？
                </p>
                <Alert>将同时删除该工作区中的所有文件和索引，此操作不可恢复。</Alert>
                <div className="flex justify-end gap-3">
                    <Button type="button" variant="secondary" onClick={onClose} disabled={submitting}>
                        取消
                    </Button>
                    <Button type="button" variant="danger" loading={submitting} onClick={remove}>
                        永久删除
                    </Button>
                </div>
            </div>
        </Dialog>
    );
}
