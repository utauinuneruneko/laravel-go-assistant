import { useState } from 'react';
import type { Citation } from '@/types/rag';

export default function CitationList({ citations }: { citations: Citation[] }) {
    const [showAll, setShowAll] = useState(false);
    if (citations.length === 0) return null;

    const visible = showAll ? citations : citations.slice(0, 2);
    return (
        <div className="mt-5 border-t border-slate-100 pt-4">
            <h4 className="text-xs font-semibold tracking-wide text-slate-500 uppercase">参考来源</h4>
            <div className="mt-3 space-y-3">
                {visible.map((citation) => (
                    <div key={citation.chunk_id} className="rounded-lg bg-slate-50 p-3">
                        <p className="text-xs font-medium text-blue-700">{citation.filename}</p>
                        <p className="mt-1.5 text-xs leading-5 text-slate-600">{citation.snippet}</p>
                    </div>
                ))}
            </div>
            {citations.length > 2 && (
                <button
                    type="button"
                    className="mt-3 text-xs font-medium text-blue-600 hover:text-blue-800"
                    onClick={() => setShowAll((value) => !value)}
                >
                    {showAll ? '收起参考来源' : `查看全部 ${citations.length} 条参考来源`}
                </button>
            )}
        </div>
    );
}
