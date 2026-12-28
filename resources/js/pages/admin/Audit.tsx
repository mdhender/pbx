import { Head, router } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Input } from '@/components/catalyst/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { AuditEvent } from '@/types';

type AuditProps = {
    events: AuditEvent[];
    filters: {
        action?: string;
    };
};

export default function Audit({ events, filters }: AuditProps) {
    return (
        <AppLayout title="Audit Log">
            <Head title="Admin · Audit Log" />
            <div className="flex flex-wrap items-center justify-between gap-4">
                <div className="w-full max-w-xs">
                    <Input
                        type="search"
                        placeholder="Filter by action (e.g. game.create)..."
                        defaultValue={filters.action ?? ''}
                        onChange={(e) =>
                            router.get(
                                '/admin/audit',
                                { action: e.target.value },
                                { preserveState: true, replace: true },
                            )
                        }
                    />
                </div>
                <a
                    href="/admin/audit/export"
                    className="inline-flex items-center rounded-lg border border-zinc-950/10 px-3 py-1.5 text-sm font-medium text-zinc-950 hover:bg-zinc-950/5 dark:border-white/15 dark:text-white dark:hover:bg-white/5"
                >
                    Export CSV
                </a>
            </div>

            {events.length === 0 ? (
                <Text className="mt-6">No matching audit events.</Text>
            ) : (
                <Table className="mt-6">
                    <TableHead>
                        <TableRow>
                            <TableHeader>Timestamp</TableHeader>
                            <TableHeader>Action</TableHeader>
                            <TableHeader>Actor</TableHeader>
                            <TableHeader>Game</TableHeader>
                            <TableHeader>Subject</TableHeader>
                        </TableRow>
                    </TableHead>
                    <TableBody>
                        {events.map((ev) => (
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
                                    {ev.actor_user_id ? `User #${ev.actor_user_id}` : 'System'}
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {ev.game_id ? `Game #${ev.game_id}` : '—'}
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {ev.subject_type ? `${ev.subject_type} #${ev.subject_id ?? ''}` : '—'}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </AppLayout>
    );
}
