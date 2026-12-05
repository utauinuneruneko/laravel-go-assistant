import { useRef, useState, type DragEvent } from 'react';
import { ACCEPT_ATTRIBUTE } from '@/features/files/constants';

export default function FileUploadZone({ onFiles }: { onFiles: (files: FileList | File[]) => void }) {
    const inputRef = useRef<HTMLInputElement>(null);
    const [dragging, setDragging] = useState(false);

    function drop(event: DragEvent<HTMLDivElement>) {
        event.preventDefault();
        setDragging(false);
        if (event.dataTransfer.files.length > 0) onFiles(event.dataTransfer.files);
    }

    return (
        <div
            className={`rounded-2xl border-2 border-dashed px-6 py-8 text-center transition ${
                dragging ? 'border-blue-500 bg-blue-50' : 'border-slate-300 bg-white hover:border-blue-400'
            }`}
            onDragOver={(event) => {
                event.preventDefault();
                setDragging(true);
            }}
            onDragLeave={() => setDragging(false)}
            onDrop={drop}
        >
            <input
                ref={inputRef}
                type="file"
                multiple
                accept={ACCEPT_ATTRIBUTE}
                className="hidden"
                onChange={(event) => {
                    if (event.target.files?.length) onFiles(event.target.files);
                    event.target.value = '';
                }}
            />
            <p className="text-sm font-medium text-slate-800">拖拽文本文件到这里，或点击选择</p>
            <p className="mt-2 text-xs leading-5 text-slate-500">
                支持 TXT、Markdown、CSV、JSON、LOG；单个文件不超过 10 MB
            </p>
            <button
                type="button"
                className="mt-4 rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
                onClick={() => inputRef.current?.click()}
            >
                选择文件
            </button>
        </div>
    );
}
