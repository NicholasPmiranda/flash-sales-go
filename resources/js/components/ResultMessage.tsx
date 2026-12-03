import type { ReactNode } from 'react';

export type ResultMessageProps =
    | { variant: 'success'; orderId: number; quantity: number; email: string }
    | { variant: 'sold-out' }
    | { variant: 'already-purchased' }
    | { variant: 'conflict' };

const neutral = {
    card: 'border-border-neutral bg-raised',
    title: 'text-fg',
    badge: 'border-border-neutral text-muted',
};

const success = {
    card: 'border-success-border bg-success-bg',
    title: 'text-success',
    badge: 'border-success-border',
};

const alert = {
    card: 'border-alert-border bg-alert-bg',
    title: 'text-alert',
    badge: 'border-alert-border',
};

function ticketLabel(quantity: number): string {
    return quantity === 1 ? '1 ingresso' : `${quantity} ingressos`;
}

export default function ResultMessage(props: ResultMessageProps) {
    switch (props.variant) {
        case 'success':
            return (
                <Card role="status" tone={success} icon={<CheckIcon />} title="Compra confirmada" status={201}>
                    Pedido #{props.orderId} · {ticketLabel(props.quantity)} para {props.email}
                </Card>
            );
        case 'sold-out':
            return (
                <Card role="alert" tone={neutral} icon={<BlockedIcon />} title="Ingressos esgotados" status={409}>
                    Não há estoque suficiente para essa quantidade.
                </Card>
            );
        case 'already-purchased':
            return (
                <Card role="alert" tone={alert} icon={<UserXIcon />} title="Este e-mail já comprou" status={409}>
                    Cada e-mail pode comprar uma única vez por evento.
                </Card>
            );
        case 'conflict':
            return (
                <Card role="alert" tone={neutral} icon={<BlockedIcon />} title="Tente novamente" status={409}>
                    Não foi possível concluir a compra. Tente novamente.
                </Card>
            );
    }
}

interface CardProps {
    role: 'status' | 'alert';
    tone: typeof neutral;
    icon: ReactNode;
    title: string;
    status: number;
    children: ReactNode;
}

function Card({ role, tone, icon, title, status, children }: CardProps) {
    return (
        <div role={role} className={`flex gap-3 rounded-[14px] border p-4 ${tone.card}`}>
            {icon}
            <div className="flex min-w-0 flex-col gap-1">
                <span className={`flex items-center gap-2 font-semibold ${tone.title}`}>
                    {title}
                    <span className={`rounded-md border px-1.5 py-0.5 font-mono text-[11px] ${tone.badge}`}>
                        {status}
                    </span>
                </span>
                <span className="text-sm wrap-anywhere text-fg-card">{children}</span>
            </div>
        </div>
    );
}

function Icon({ stroke, children }: { stroke: string; children: ReactNode }) {
    return (
        <svg
            width="22"
            height="22"
            viewBox="0 0 24 24"
            fill="none"
            stroke={stroke}
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
            className="flex-none"
        >
            {children}
        </svg>
    );
}

function CheckIcon() {
    return (
        <Icon stroke="#5EE0A8">
            <circle cx="12" cy="12" r="9" />
            <path d="m8 12 3 3 5-6" />
        </Icon>
    );
}

function BlockedIcon() {
    return (
        <Icon stroke="#FFB020">
            <circle cx="12" cy="12" r="9" />
            <path d="M5.6 5.6l12.8 12.8" />
        </Icon>
    );
}

function UserXIcon() {
    return (
        <Icon stroke="#FF8A6B">
            <circle cx="9" cy="8" r="4" />
            <path d="M2 21a7 7 0 0 1 14 0M17 8l5 5M22 8l-5 5" />
        </Icon>
    );
}
