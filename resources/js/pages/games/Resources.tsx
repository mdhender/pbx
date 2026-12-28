import { Head } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import AppLayout from '@/layouts/AppLayout';
import type { Game, GameFile } from '@/types';

type ResourcesProps = {
    game: Game;
    resources: GameFile[];
};

export default function Resources({ game, resources }: ResourcesProps) {
    return (
        <AppLayout title={`${game.name} · Resources`}>
            <Head title={`${game.name} · Resources`} />
            <div className="mb-6">
                <Button plain href={`/games/${game.id}`}>
                    Back to game
                </Button>
            </div>

            <Table>
                <TableHead>
                    <TableRow>
                        <TableHeader>Filename</TableHeader>
                        <TableHeader>Version</TableHeader>
                        <TableHeader>Uploaded</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {resources.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={4} className="text-zinc-500">
                                No game resources have been uploaded yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        resources.map((res) => (
                            <TableRow key={res.id}>
                                <TableCell className="font-medium">{res.original_name}</TableCell>
                                <TableCell className="text-zinc-500">v{res.version}</TableCell>
                                <TableCell className="text-zinc-500">
                                    {new Date(res.created_at).toLocaleDateString()}
                                </TableCell>
                                <TableCell className="text-right">
                                    <a
                                        href={`/games/${game.id}/resources/${res.id}`}
                                        className="text-sm font-medium text-zinc-950 hover:underline dark:text-white"
                                    >
                                        Download
                                    </a>
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>
        </AppLayout>
    );
}
