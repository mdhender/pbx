import { Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import GmLayout from '@/layouts/GmLayout';
import type { GameInstance, Turn } from '@/types';

type IndexProps = {
    game: GameInstance;
    turns: Turn[];
    has_open_turn: boolean;
};

function stateColor(state: Turn['state']) {
    switch (state) {
        case 'open':
            return 'emerald' as const;
        case 'locked':
            return 'amber' as const;
        case 'published':
            return 'blue' as const;
        default:
            return 'zinc' as const;
    }
}

export default function Index({ game, turns }: IndexProps) {
    return (
        <GmLayout game={game}>
            <Head title={`${game.name} · Turns`} />
            <div className="flex flex-wrap items-center justify-between gap-4">
                <Text>Manage turn deadlines and lifecycle states (Draft → Open → Locked → Published → Archived).</Text>
                {game.status === 'active' && <Button href={`/gm/${game.id}/turns/create`}>New draft turn</Button>}
            </div>

            <Table className="mt-6">
                <TableHead>
                    <TableRow>
                        <TableHeader>Turn</TableHeader>
                        <TableHeader>State</TableHeader>
                        <TableHeader>Deadline (UTC)</TableHeader>
                        <TableHeader>Published</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {turns.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={5} className="text-zinc-500">
                                No turns created yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        turns.map((turn) => (
                            <TableRow key={turn.id}>
                                <TableCell className="font-medium">Turn {turn.label}</TableCell>
                                <TableCell>
                                    <Badge color={stateColor(turn.state)}>{turn.state}</Badge>
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {turn.deadline_at ? new Date(turn.deadline_at).toUTCString() : '—'}
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {turn.published_at ? new Date(turn.published_at).toLocaleString() : '—'}
                                </TableCell>
                                <TableCell className="text-right">
                                    <Button plain href={`/gm/${game.id}/turns/${turn.id}`}>
                                        Manage
                                    </Button>
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>
        </GmLayout>
    );
}
