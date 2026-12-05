import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import type { QuestionEntry } from '@/features/questions/types';
import CitationList from './CitationList';

interface AnswerCardProps {
    entry: QuestionEntry;
    onRetry: (question: string) => void;
    onOpenFiles: () => void;
}

export default function AnswerCard({ entry, onRetry, onOpenFiles }: AnswerCardProps) {
    return (
        <article className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
            <h3 className="text-sm font-semibold text-slate-900">{entry.question}</h3>
            {entry.status === 'loading' && (
                <div className="mt-5 flex items-center gap-3 text-sm text-slate-500">
                    <span className="size-4 animate-spin rounded-full border-2 border-blue-600 border-t-transparent" />
                    正在检索文档并生成回答…
                </div>
            )}
            {entry.status === 'error' && (
                <div className="mt-4">
                    <Alert>
                        <p>
                            {entry.errorCode === 'no_chunks'
                                ? '当前工作区还没有可用索引，请先上传文本文件并等待索引完成。'
                                : entry.error}
                        </p>
                        <div className="mt-3 flex gap-3">
                            {entry.errorCode === 'no_chunks' ? (
                                <Button type="button" variant="secondary" className="px-3 py-1.5" onClick={onOpenFiles}>
                                    前往文件管理
                                </Button>
                            ) : (
                                <Button
                                    type="button"
                                    variant="secondary"
                                    className="px-3 py-1.5"
                                    onClick={() => onRetry(entry.question)}
                                >
                                    重试
                                </Button>
                            )}
                        </div>
                    </Alert>
                </div>
            )}
            {entry.status === 'success' && entry.result && (
                <div className="mt-4">
                    <p className="text-sm leading-7 whitespace-pre-wrap text-slate-700">{entry.result.answer}</p>
                    <CitationList citations={entry.result.citations} />
                </div>
            )}
        </article>
    );
}
