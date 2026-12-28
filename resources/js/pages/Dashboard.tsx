import { Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Subheading } from '@/components/catalyst/heading';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Membership } from '@/types';

type DashboardProps = {
    memberships: Membership[];
};

export default function Dashboard({ memberships }: DashboardProps) {
    return (
        <AppLayout title="My Games">
            <Head title="My Games" />
            <Text>Games you play or gamemaster are listed below.</Text>
            <Divider className="my-6" />

            {memberships.length === 0 ? (
                <div className="rounded-xl border border-dashed border-zinc-950/15 p-8 text-center dark:border-white/15">
                    <Subheading>No games yet</Subheading>
                    <Text className="mt-2">
                        Once you are invited to a game as a player or assigned as a gamemaster, your active turns and
                        reports will appear here.
                    </Text>
                </div>
            ) : (
                <Table>
                    <TableHead>
                        <TableRow>
                            <TableHeader>Game</TableHeader>
                            <TableHeader>Slug</TableHeader>
                            <TableHeader>Role</TableHeader>
                            <TableHeader>Status</TableHeader>
                            <TableHeader className="text-right">Action</TableHeader>
                        </TableRow>
                    </TableHead>
                    <TableBody>
                        {memberships.map((m) => (
                            <TableRow key={m.id}>
                                <TableCell className="font-medium">{m.game?.name ?? `Game #${m.game_id}`}</TableCell>
                                <TableCell>
                                    <Code>{m.game?.slug ?? '—'}</Code>
                                </TableCell>
                                <TableCell>
                                    <Badge color={m.role === 'gamemaster' ? 'purple' : 'blue'}>
                                        {m.role === 'gamemaster' ? 'Gamemaster' : 'Player'}
                                    </Badge>
                                </TableCell>
                                <TableCell>
                                    <Badge
                                        color={
                                            m.status === 'active' && m.game?.status === 'active' ? 'emerald' : 'zinc'
                                        }
                                    >
                                        {m.game?.status === 'archived'
                                            ? 'Archived'
                                            : m.status === 'retired'
                                              ? 'Retired'
                                              : 'Active'}
                                    </Badge>
                                </TableCell>
                                <TableCell className="text-right">
                                    {m.role === 'gamemaster' && m.status === 'active' ? (
                                        <Button plain href={`/gm/${m.game_id}`}>
                                            Manage
                                        </Button>
                                    ) : m.role === 'player' ? (
                                        <Button plain href={`/games/${m.game_id}`}>
                                            Open
                                        </Button>
                                    ) : null}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </AppLayout>
    );
}
