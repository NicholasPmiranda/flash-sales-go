import type { InputHTMLAttributes } from 'react';

interface Props extends Omit<InputHTMLAttributes<HTMLInputElement>, 'id' | 'type' | 'autoComplete' | 'placeholder'> {
    error?: string;
}

export default function EmailField({ error, name = 'email', ...input }: Props) {
    const invalid = Boolean(error);

    return (
        <div className="flex flex-col gap-2">
            <label htmlFor="email" className="text-sm font-medium">
                E-mail
            </label>
            <input
                {...input}
                id="email"
                name={name}
                type="email"
                autoComplete="email"
                placeholder="voce@email.com"
                aria-invalid={invalid}
                aria-describedby={invalid ? 'email-error' : undefined}
                className={`box-border h-[52px] rounded-xl border bg-bg px-4 font-sans text-base text-fg focus:shadow-[0_0_0_3px_rgba(255,176,32,0.2)] ${
                    invalid ? 'border-critical' : 'border-border focus:border-accent'
                }`}
            />
            {invalid && (
                <span id="email-error" className="flex items-center gap-2 text-[13px] text-alert">
                    <span className="rounded-md border border-alert-border px-1.5 py-0.5 font-mono text-[11px] font-bold">
                        422
                    </span>
                    {error}
                </span>
            )}
        </div>
    );
}
