export default function AppHeader() {
    return (
        <header className="mx-auto flex max-w-[1120px] flex-wrap items-center justify-between gap-4 px-8 py-6">
            <div className="flex items-center gap-2.5">
                <span className="flex size-9 items-center justify-center rounded-[10px] bg-accent">
                    <svg
                        width="20"
                        height="20"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="#14110A"
                        strokeWidth="2.2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                        aria-hidden="true"
                    >
                        <path d="M13 2 4 14h7l-1 8 9-12h-7l1-8z" />
                    </svg>
                </span>
                <span className="font-display text-[19px] font-bold tracking-[-0.01em] text-fg">Flash Sale</span>
            </div>
            <div className="flex items-center gap-2 text-[13px] text-muted">
                <span>Rodando em</span>
                <span className="rounded-full border border-border bg-raised px-3 py-1.5 font-mono text-[13px] font-bold text-fg">
                    Laravel for Go
                </span>
            </div>
        </header>
    );
}
