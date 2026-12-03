interface Props {
    remaining: number;
    total: number;
    sold: number;
}

function stockPercent(remaining: number, total: number): number {
    return Math.round((remaining / Math.max(1, total)) * 100);
}

export default function StockCounter({ remaining, total, sold }: Props) {
    const pct = stockPercent(remaining, total);
    const soldOut = remaining <= 0;
    const critical = pct <= 20;

    const numberColor = soldOut ? 'text-subtle' : critical ? 'text-alert' : 'text-fg';
    const barColor = critical ? 'bg-critical' : 'bg-accent';

    return (
        <div className="flex flex-col gap-4 rounded-[20px] border border-border bg-surface p-7">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-[15px] font-semibold">Ingressos restantes</span>
                <span className="inline-flex items-center gap-2 text-[13px] text-muted">
                    <span className="size-2 animate-pulse-fast rounded-full bg-success" />
                    ao vivo · atualiza a cada 1s
                </span>
            </div>
            <div className="flex items-baseline gap-2.5">
                <span className={`font-mono text-[96px] leading-none font-bold tracking-[-0.04em] ${numberColor}`}>
                    {remaining}
                </span>
                <span className="font-mono text-2xl text-muted">/ {total}</span>
            </div>
            <div
                className="h-2.5 overflow-hidden rounded-full bg-border"
                role="progressbar"
                aria-label="Estoque restante"
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={pct}
            >
                <div
                    className={`h-full rounded-full transition-[width] duration-400 ease-[ease] ${barColor}`}
                    style={{ width: soldOut ? '0%' : `${pct}%` }}
                />
            </div>
            <div className="flex justify-between gap-3 text-sm text-muted">
                <span>{sold} vendidos</span>
                <span>{pct}% do estoque</span>
            </div>
        </div>
    );
}
