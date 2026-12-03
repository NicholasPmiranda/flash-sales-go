export type BuyButtonState = 'idle' | 'sending' | 'sold-out';

interface Props {
    state?: BuyButtonState;
}

const base = 'h-14 w-full rounded-[14px] font-display text-lg font-bold';

export default function BuyButton({ state = 'idle' }: Props) {
    if (state === 'sold-out') {
        return (
            <button
                type="submit"
                disabled
                className={`${base} cursor-not-allowed border border-border bg-raised text-muted`}
            >
                Esgotado
            </button>
        );
    }

    if (state === 'sending') {
        return (
            <button
                type="submit"
                disabled
                aria-busy="true"
                className={`${base} flex cursor-progress items-center justify-center gap-2.5 border-0 bg-accent text-on-accent opacity-75`}
            >
                <svg
                    width="20"
                    height="20"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="#14110A"
                    strokeWidth="2.5"
                    strokeLinecap="round"
                    aria-hidden="true"
                    className="animate-spin-fast"
                >
                    <path d="M21 12a9 9 0 1 1-9-9" />
                </svg>
                Processando compra…
            </button>
        );
    }

    return (
        <button type="submit" className={`${base} cursor-pointer border-0 bg-accent text-on-accent`}>
            Comprar
        </button>
    );
}
