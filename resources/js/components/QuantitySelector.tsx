export const QUANTITIES = [1, 2, 3, 4] as const;

export type Quantity = (typeof QUANTITIES)[number];

interface Props {
    value?: Quantity;
    onChange: (quantity: Quantity) => void;
    disabled?: boolean;
}

export default function QuantitySelector({ value = 1, onChange, disabled = false }: Props) {
    return (
        <fieldset className="m-0 min-w-0 border-0 p-0" disabled={disabled}>
            <legend className="mb-2 p-0 text-sm font-medium">Quantidade</legend>
            <div className="grid grid-cols-4 gap-2">
                {QUANTITIES.map((quantity) => {
                    const selected = quantity === value;

                    return (
                        <button
                            key={quantity}
                            type="button"
                            aria-pressed={selected}
                            onClick={() => onChange(quantity)}
                            className={`h-12 cursor-pointer rounded-xl border font-mono text-base font-bold disabled:cursor-not-allowed ${
                                selected
                                    ? 'border-accent bg-accent text-on-accent'
                                    : 'border-border bg-transparent text-fg'
                            }`}
                        >
                            {quantity}
                        </button>
                    );
                })}
            </div>
            <span className="mt-2 block text-[13px] text-muted">Até 4 ingressos por e-mail.</span>
        </fieldset>
    );
}
