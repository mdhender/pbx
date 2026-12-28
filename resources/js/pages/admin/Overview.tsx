import { Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Divider } from '@/components/catalyst/divider';
import { Subheading } from '@/components/catalyst/heading';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { AuditEvent } from '@/types';

type OverviewProps = {
    stats: {
        active_accounts: number;
        suspended_accounts: number;
        active_games: number;
        archived_games: number;
        pending_invitations: number;
    };
    recent_events: AuditEvent[];
};

export default function Overview({ stats, recent_events }: OverviewProps) {
    const cards = [
        { label: 'Active accounts', value: stats.active_accounts, sub: `${stats.suspended_accounts} suspended` },
        { label: 'Active games', value: stats.active_games, sub: `${stats.archived_games} archived` },
        { label: 'Pending invitations', value: stats.pending_invitations, sub: 'Unexpired & unrevoked' },
    ];

    return (
        <AppLayout title="Administration">
            <Head title="Admin Overview" />
            <div className="grid gap-6 sm:grid-cols-3">
                {cards.map((card) => (
                    <div key={card.label} className="rounded-xl border border-zinc-950/10 p-5 dark:border-white/10">
                        <Text>{card.label}</Text>
                        <div className="mt-2 text-3xl font-semibold text-zinc-950 dark:text-white">{card.value}</div>
                        <div className="mt-1 text-xs text-zinc-500 dark:text-zinc-400">{card.sub}</div>
                    </div>
                ))}
            </div>

            <Divider className="my-8" soft />

            <Subheading>Recent activity</Subheading>
            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>When</TableHeader>
                        <TableHeader>Action</TableHeader>
                        <TableHeader>Subject</TableHeader>
                        <TableHeader>Actor</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {recent_events.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={4} className="text-zinc-500">
                                No audit events recorded yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        recent_events.map((ev) => (
                            <TableRow key={ev.id}>
                                <TableCell className="text-zinc-500">
                                    {new Date(ev.occurred_at).toLocaleString()}
                                </TableCell>
                                <TableCell>
                                    <Badge color="zinc">
                                        <Code>{ev.action}</Code>
                                    </Badge>
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {ev.subject_type ? `${ev.subject_type} #${ev.subject_id ?? ''}` : '—'}
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {ev.actor_user_id ? `User #${ev.actor_user_id}` : 'System'}
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>
        </AppLayout>
    );
}
