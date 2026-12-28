import { Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Game } from '@/types';

type IndexProps = {
    games: Game[];
};

export default function Index({ games }: IndexProps) {
    return (
        <AppLayout title="Games">
            <Head title="Admin · Games" />
            <div className="flex flex-wrap items-end justify-between gap-4">
                <Text>Create and manage games hosted on this exchange.</Text>
                <Button href="/admin/games/create">Create game</Button>
            </div>

            <Table className="mt-6">
                <TableHead>
                    <TableRow>
                        <TableHeader>Name</TableHeader>
                        <TableHeader>Slug</TableHeader>
                        <TableHeader>Instances</TableHeader>
                        <TableHeader>Status</TableHeader>
                        <TableHeader>Created</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {games.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={6} className="text-zinc-500">
                                No games created yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        games.map((game) => (
                            <TableRow key={game.id}>
                                <TableCell className="font-medium">{game.name}</TableCell>
                                <TableCell>
                                    <Code>{game.slug}</Code>
                                </TableCell>
                                <TableCell className="text-zinc-500">{game.instances?.length ?? 0}</TableCell>
                                <TableCell>
                                    <Badge color={game.status === 'active' ? 'emerald' : 'zinc'}>
                                        {game.status === 'active' ? 'Active' : 'Archived'}
                                    </Badge>
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {new Date(game.created_at).toLocaleDateString()}
                                </TableCell>
                                <TableCell className="text-right">
                                    <Button plain href={`/admin/games/${game.id}/edit`}>
                                        Edit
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
