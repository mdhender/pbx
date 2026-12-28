import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Heading } from '@/components/catalyst/heading';
import { Link } from '@/components/catalyst/link';
import { Code } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { GameInstance, SharedProps } from '@/types';

type GmLayoutProps = {
    game: GameInstance;
    children: ReactNode;
};

export default function GmLayout({ game, children }: GmLayoutProps) {
    const pathname = usePage<SharedProps>().url.split('?')[0];
    const base = `/gm/${game.id}`;

    const tabs = [
        { label: 'Overview', href: base, active: pathname === base },
        { label: 'Turns', href: `${base}/turns`, active: pathname.startsWith(`${base}/turns`) },
        {
            label: 'Players & Positions',
            href: `${base}/players`,
            active: pathname.startsWith(`${base}/players`) || pathname.startsWith(`${base}/positions`),
        },
        { label: 'Content', href: `${base}/content`, active: pathname.startsWith(`${base}/content`) },
        { label: 'Settings', href: `${base}/settings`, active: pathname.startsWith(`${base}/settings`) },
    ];

    return (
        <AppLayout>
            <div className="flex flex-wrap items-center justify-between gap-4">
                <div>
                    <div className="flex items-center gap-3">
                        <Heading>{game.game ? `${game.game.name} · ${game.name}` : game.name}</Heading>
                        <Badge color="purple">Gamemaster</Badge>
                        {game.status === 'archived' && <Badge color="zinc">Archived</Badge>}
                    </div>
                    <div className="mt-1">
                        <Code>{game.game ? `${game.game.slug}/${game.slug}` : game.slug}</Code>
                    </div>
                </div>
            </div>

            <nav className="mt-6 flex flex-wrap gap-6 border-b border-zinc-950/10 dark:border-white/10">
                {tabs.map((tab) => (
                    <Link
                        key={tab.href}
                        href={tab.href}
                        className={`-mb-px border-b-2 pb-3 text-sm font-medium ${
                            tab.active
                                ? 'border-zinc-950 text-zinc-950 dark:border-white dark:text-white'
                                : 'border-transparent text-zinc-500 hover:border-zinc-300 hover:text-zinc-700 dark:text-zinc-400 dark:hover:text-zinc-200'
                        }`}
                    >
                        {tab.label}
                    </Link>
                ))}
            </nav>

            <div className="mt-6">{children}</div>
        </AppLayout>
    );
}
