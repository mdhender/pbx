import { Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import AppLayout from '@/layouts/AppLayout';
import type { Game, Turn } from '@/types';

type HistoryProps = {
    game: Game;
    turns: Turn[];
};

export default function History({ game, turns }: HistoryProps) {
    return (
        <AppLayout title={`${game.name} · Turn History`}>
            <Head title={`${game.name} · History`} />
            <div className="mb-6">
                <Button plain href={`/games/${game.id}`}>
                    Back to game
                </Button>
            </div>

            <Table>
                <TableHead>
                    <TableRow>
                        <TableHeader>Turn</TableHeader>
                        <TableHeader>State</TableHeader>
                        <TableHeader>Published</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {turns.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={4} className="text-zinc-500">
                                No published turns yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        turns.map((turn) => (
                            <TableRow key={turn.id}>
                                <TableCell className="font-medium">Turn {turn.label}</TableCell>
                                <TableCell>
                                    <Badge color={turn.state === 'published' ? 'blue' : 'zinc'}>{turn.state}</Badge>
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {turn.published_at ? new Date(turn.published_at).toLocaleString() : '—'}
                                </TableCell>
                                <TableCell className="text-right">
                                    <Button plain href={`/games/${game.id}/history/${turn.id}`}>
                                        View files
                                    </Button>
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>
        </AppLayout>
    );
}
