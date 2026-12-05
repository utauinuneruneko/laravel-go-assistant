import EmptyState from '@/components/ui/EmptyState';
import AnswerCard from '@/features/questions/AnswerCard';
import QuestionComposer from '@/features/questions/QuestionComposer';
import type { useQuestions } from '@/features/questions/useQuestions';

type QuestionManager = ReturnType<typeof useQuestions>;

const examples = ['这个知识库包含哪些主要内容？', '请总结文档中的关键步骤', '有哪些需要特别注意的限制？'];

export default function QuestionsPanel({
    manager,
    onOpenFiles,
}: {
    manager: QuestionManager;
    onOpenFiles: () => void;
}) {
    return (
        <div className="space-y-6 pt-6">
            <QuestionComposer submitting={manager.submitting} onSubmit={manager.submit} />
            {manager.entries.length === 0 ? (
                <EmptyState
                    title="向知识库提问"
                    description="回答仅基于当前工作区已完成的索引，并附上参考来源。"
                    action={
                        <div className="flex flex-wrap justify-center gap-2">
                            {examples.map((example) => (
                                <button
                                    key={example}
                                    type="button"
                                    className="rounded-full border border-slate-300 px-3 py-1.5 text-xs text-slate-600 hover:border-blue-400 hover:text-blue-700"
                                    onClick={() => void manager.submit(example)}
                                >
                                    {example}
                                </button>
                            ))}
                        </div>
                    }
                />
            ) : (
                <div className="space-y-4">
                    {manager.entries.map((entry) => (
                        <AnswerCard
                            key={entry.localId}
                            entry={entry}
                            onRetry={(question) => void manager.submit(question)}
                            onOpenFiles={onOpenFiles}
                        />
                    ))}
                </div>
            )}
        </div>
    );
}
