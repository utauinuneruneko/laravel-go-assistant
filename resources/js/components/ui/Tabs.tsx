interface TabsProps {
    items: { id: string; label: string }[];
    value: string;
    onChange: (value: string) => void;
}

export default function Tabs({ items, value, onChange }: TabsProps) {
    return (
        <div role="tablist" className="flex gap-1 border-b border-slate-200">
            {items.map((item) => {
                const active = item.id === value;
                return (
                    <button
                        key={item.id}
                        type="button"
                        role="tab"
                        aria-selected={active}
                        className={`border-b-2 px-4 py-3 text-sm font-medium transition ${
                            active
                                ? 'border-blue-600 text-blue-700'
                                : 'border-transparent text-slate-500 hover:text-slate-800'
                        }`}
                        onClick={() => onChange(item.id)}
                    >
                        {item.label}
                    </button>
                );
            })}
        </div>
    );
}
