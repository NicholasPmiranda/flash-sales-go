import { useEffect, useRef, useState, type FormEvent } from 'react';

import AppHeader from '../components/AppHeader';
import BuyButton from '../components/BuyButton';
import EmailField from '../components/EmailField';
import QuantitySelector, { type Quantity } from '../components/QuantitySelector';
import ResultMessage, { type ResultMessageProps } from '../components/ResultMessage';
import StockCounter from '../components/StockCounter';

interface Event {
    id: number;
    name: string;
    price_cents: number;
}

interface Stats {
    total_tickets: number;
    sold_tickets: number;
    orders_count: number;
    remaining_tickets: number;
}

interface Props {
    event: Event;
    stats: Stats;
}

const currency = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' });

function formatPrice(cents: number): string {
    return currency.format(cents / 100);
}

const POLL_INTERVAL_MS = 1000;

function useLiveStats(eventId: number, initial: Stats): Stats {
    const [stats, setStats] = useState(initial);

    useEffect(() => {
        let active = true;

        const refresh = async () => {
            try {
                const response = await fetch(`/api/events/${eventId}/stats`, {
                    headers: { Accept: 'application/json' },
                });
                if (!response.ok) return;

                const next = (await response.json()) as Stats;
                if (active) setStats(next);
            } catch {
                // Keep the last known stock on network failures; the next tick retries.
            }
        };

        const timer = setInterval(() => void refresh(), POLL_INTERVAL_MS);

        return () => {
            active = false;
            clearInterval(timer);
        };
    }, [eventId]);

    return stats;
}

type Outcome = ResultMessageProps | { variant: 'error' };

type FieldErrors = Record<string, string>;

const CONFLICTS: Record<string, ResultMessageProps> = {
    sold_out: { variant: 'sold-out' },
    already_purchased: { variant: 'already-purchased' },
    conflict: { variant: 'conflict' },
};

const INVALID_EMAIL = 'Informe um e-mail válido.';

interface CheckoutResult {
    outcome?: Outcome;
    errors?: FieldErrors;
}

async function placeOrder(eventId: number, email: string, quantity: Quantity): Promise<CheckoutResult> {
    const response = await fetch('/api/checkout', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify({ event_id: eventId, email, quantity }),
    });
    const body = (await response.json().catch(() => ({}))) as Record<string, unknown>;

    if (response.status === 201) {
        return {
            outcome: {
                variant: 'success',
                orderId: Number(body.id),
                quantity: Number(body.quantity),
                email: String(body.email),
            },
        };
    }

    if (response.status === 409) {
        return { outcome: CONFLICTS[String(body.error)] ?? CONFLICTS.conflict };
    }

    if (response.status === 422) {
        return { errors: firstMessages(body.errors) };
    }

    return { outcome: { variant: 'error' } };
}

function firstMessages(errors: unknown): FieldErrors {
    if (typeof errors !== 'object' || errors === null) return {};

    const messages: FieldErrors = {};
    for (const [field, value] of Object.entries(errors)) {
        const message = Array.isArray(value) ? value[0] : value;
        if (typeof message === 'string') messages[field] = message;
    }

    return messages;
}

export default function Checkout({ event, stats: initialStats }: Props) {
    const price = formatPrice(event.price_cents);
    const stats = useLiveStats(event.id, initialStats);
    const soldOut = stats.remaining_tickets <= 0;

    const [email, setEmail] = useState('');
    const [quantity, setQuantity] = useState<Quantity>(1);
    const [sending, setSending] = useState(false);
    const [outcome, setOutcome] = useState<Outcome | null>(null);
    const [errors, setErrors] = useState<FieldErrors>({});
    const inFlight = useRef(false);
    const lastRemaining = useRef(stats.remaining_tickets);

    useEffect(() => {
        // A restock (benchmark reset) makes an earlier sold-out answer stale.
        if (stats.remaining_tickets > lastRemaining.current) {
            setOutcome((current) => (current?.variant === 'sold-out' ? null : current));
        }
        lastRemaining.current = stats.remaining_tickets;
    }, [stats.remaining_tickets]);

    const submit = async (e: FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        if (inFlight.current || soldOut) return;

        inFlight.current = true;
        setSending(true);
        setOutcome(null);
        setErrors({});

        try {
            const result = await placeOrder(event.id, email.trim(), quantity);
            setOutcome(result.outcome ?? null);
            setErrors(result.errors ?? {});
        } catch {
            setOutcome({ variant: 'error' });
        } finally {
            inFlight.current = false;
            setSending(false);
        }
    };

    const clearError = (field: string) => {
        setErrors((current) => {
            if (!(field in current)) return current;

            const next = { ...current };
            delete next[field];
            return next;
        });
    };

    const { email: emailError, ...otherErrors } = errors;
    const showSoldOutCard = soldOut || outcome?.variant === 'sold-out';

    return (
        <div className="min-h-screen bg-bg text-fg">
            <AppHeader />
            <main className="mx-auto flex max-w-[1120px] flex-wrap items-start gap-8 px-8 pt-4 pb-16">
                <section className="flex min-w-0 flex-[999_1_520px] flex-col gap-4">
                    <span className="inline-flex items-center gap-2 self-start text-[13px] font-semibold tracking-[0.08em] text-accent uppercase">
                        <span className="size-2 animate-pulse rounded-full bg-accent" />
                        Venda relâmpago
                    </span>
                    <h1 className="m-0 mb-4 font-display text-[56px] leading-[1.05] font-bold tracking-[-0.02em]">
                        {event.name}
                    </h1>
                    <StockCounter
                        remaining={stats.remaining_tickets}
                        total={stats.total_tickets}
                        sold={stats.sold_tickets}
                    />
                </section>

                <aside className="box-border flex min-w-0 flex-[1_1_380px] flex-col gap-5 rounded-[20px] border border-border bg-surface p-7">
                    <div className="flex flex-col gap-1.5">
                        <h2 className="m-0 font-display text-2xl font-bold">Garanta seu ingresso</h2>
                        <div className="flex justify-between text-[15px] text-muted">
                            <span>Preço unitário</span>
                            <span className="font-mono text-fg">{price}</span>
                        </div>
                    </div>

                    <form noValidate onSubmit={(e) => void submit(e)} className="m-0 flex flex-col gap-5">
                        <EmailField
                            value={email}
                            onChange={(e) => {
                                setEmail(e.target.value);
                                clearError('email');
                            }}
                            error={emailError ? INVALID_EMAIL : undefined}
                        />
                        <QuantitySelector
                            value={quantity}
                            onChange={(next) => {
                                setQuantity(next);
                                clearError('quantity');
                            }}
                            disabled={sending}
                        />
                        <div className="flex items-baseline justify-between border-t border-border pt-4">
                            <span className="text-[15px] text-muted">Total</span>
                            <span className="font-mono text-lg font-bold">
                                {quantity} × {price}
                            </span>
                        </div>
                        {Object.entries(otherErrors).map(([field, message]) => (
                            <span key={field} role="alert" className="text-[13px] text-alert">
                                {message}
                            </span>
                        ))}
                        <BuyButton state={sending ? 'sending' : soldOut ? 'sold-out' : 'idle'} />
                    </form>

                    {outcome?.variant === 'error' && (
                        <span role="alert" className="text-center text-sm text-alert">
                            Algo deu errado ao processar sua compra. Tente novamente.
                        </span>
                    )}
                    {outcome && outcome.variant !== 'error' && outcome.variant !== 'sold-out' && (
                        <ResultMessage {...outcome} />
                    )}
                    {showSoldOutCard && <ResultMessage variant="sold-out" />}

                    <span className="text-center text-xs text-footer">Pagamento simulado · um pedido por e-mail</span>
                </aside>
            </main>
        </div>
    );
}
