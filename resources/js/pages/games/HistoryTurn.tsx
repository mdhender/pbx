import { Head, router } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import AppLayout from '@/layouts/AppLayout';
import type { Game, GameFile, Turn } from '@/types';

type HistoryTurnProps = {
    game: Game;
    turn: Turn;
    files: GameFile[];
    hidden_count: number;
};

export default function HistoryTurn({ game, turn, files, hidden_count }: HistoryTurnProps) {
    return (
        <AppLayout title={`${game.name} · Turn ${turn.label}`}>
            <Head title={`${game.name} · Turn ${turn.label}`} />
            <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
                <Button plain href={`/games/${game.id}/history`}>
                    Back to history
                </Button>
                <div className="flex gap-3">
                    {hidden_count > 0 && (
                        <Button outline onClick={() => router.delete(`/games/${game.id}/history/${turn.id}/hidden`)}>
                            Restore {hidden_count} hidden file(s)
                        </Button>
                    )}
                    <a
                        href={`/games/${game.id}/history/${turn.id}/archive`}
                        className="inline-flex items-center rounded-lg border border-zinc-950/10 px-3 py-1.5 text-sm font-medium text-zinc-950 hover:bg-zinc-950/5 dark:border-white/15 dark:text-white dark:hover:bg-white/5"
                    >
                        Download ZIP
                    </a>
                </div>
            </div>

            <Table>
                <TableHead>
                    <TableRow>
                        <TableHeader>Category</TableHeader>
                        <TableHeader>Filename</TableHeader>
                        <TableHeader>Version</TableHeader>
                        <TableHeader className="text-right">Actions</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {files.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={4} className="text-zinc-500">
                                No visible files for this turn.
                            </TableCell>
                        </TableRow>
                    ) : (
                        files.map((f) => {
                            const downloadHref =
                                f.category === 'order'
                                    ? `/games/${game.id}/orders/${f.id}`
                                    : `/games/${game.id}/reports/${f.id}`;
                            return (
                                <TableRow key={f.id}>
                                    <TableCell>
                                        <Badge color={f.category === 'order' ? 'zinc' : 'blue'}>{f.category}</Badge>
                                    </TableCell>
                                    <TableCell className="font-medium">{f.original_name}</TableCell>
                                    <TableCell className="text-zinc-500">v{f.version}</TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-3">
                                            <a
                                                href={downloadHref}
                                                className="text-sm font-medium text-zinc-950 hover:underline dark:text-white"
                                            >
                                                Download
                                            </a>
                                            {f.category !== 'shared_report' && (
                                                <Button
                                                    plain
                                                    onClick={() =>
                                                        router.post(
                                                            `/games/${game.id}/history/${turn.id}/files/${f.id}/hide`,
                                                        )
                                                    }
                                                >
                                                    Hide
                                                </Button>
                                            )}
                                        </div>
                                    </TableCell>
                                </TableRow>
                            );
                        })
                    )}
                </TableBody>
            </Table>
        </AppLayout>
    );
}
