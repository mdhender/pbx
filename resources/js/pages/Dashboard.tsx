import { Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Subheading } from '@/components/catalyst/heading';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Game, GameInstance, Membership } from '@/types';

type GMGameGroup = {
    game: Game;
    instances: GameInstance[];
};

type DashboardProps = {
    gm_games: GMGameGroup[];
    player_memberships: Membership[];
};

export default function Dashboard({ gm_games, player_memberships }: DashboardProps) {
    const hasAny = gm_games.length > 0 || player_memberships.length > 0;

    return (
        <AppLayout title="My Games">
            <Head title="My Games" />
            <Text>Games you gamemaster or play in are listed below.</Text>
            <Divider className="my-6" />

            {!hasAny ? (
                <div className="rounded-xl border border-dashed border-zinc-950/15 p-8 text-center dark:border-white/15">
                    <Subheading>No games yet</Subheading>
                    <Text className="mt-2">
                        Once you are invited to a game instance as a player or assigned as a gamemaster, your active
                        turns and reports will appear here.
                    </Text>
                </div>
            ) : (
                <div className="space-y-10">
                    {gm_games.length > 0 && (
                        <section className="space-y-6">
                            <Subheading>Gamemaster</Subheading>
                            {gm_games.map(({ game, instances }) => (
                                <div
                                    key={game.id}
                                    className="rounded-xl border border-zinc-950/10 p-5 dark:border-white/10"
                                >
                                    <div className="flex flex-wrap items-center justify-between gap-4">
                                        <div className="flex items-center gap-3">
                                            <Subheading>{game.name}</Subheading>
                                            <Code>{game.slug}</Code>
                                            {game.status === 'archived' && <Badge color="zinc">Archived</Badge>}
                                        </div>
                                        {game.status === 'active' && (
                                            <Button href={`/gm/games/${game.id}/instances/create`}>
                                                Create instance
                                            </Button>
                                        )}
                                    </div>

                                    {instances.length === 0 ? (
                                        <Text className="mt-4">
                                            No instances created yet. Create an instance (e.g. g1) to start running
                                            turns and inviting players.
                                        </Text>
                                    ) : (
                                        <Table className="mt-4">
                                            <TableHead>
                                                <TableRow>
                                                    <TableHeader>Instance</TableHeader>
                                                    <TableHeader>Slug</TableHeader>
                                                    <TableHeader>Status</TableHeader>
                                                    <TableHeader className="text-right">Action</TableHeader>
                                                </TableRow>
                                            </TableHead>
                                            <TableBody>
                                                {instances.map((inst) => (
                                                    <TableRow key={inst.id}>
                                                        <TableCell className="font-medium">{inst.name}</TableCell>
                                                        <TableCell>
                                                            <Code>
                                                                {game.slug}/{inst.slug}
                                                            </Code>
                                                        </TableCell>
                                                        <TableCell>
                                                            <Badge
                                                                color={inst.status === 'active' ? 'emerald' : 'zinc'}
                                                            >
                                                                {inst.status === 'active' ? 'Active' : 'Archived'}
                                                            </Badge>
                                                        </TableCell>
                                                        <TableCell className="text-right">
                                                            <Button plain href={`/gm/${inst.id}`}>
                                                                Manage
                                                            </Button>
                                                        </TableCell>
                                                    </TableRow>
                                                ))}
                                            </TableBody>
                                        </Table>
                                    )}
                                </div>
                            ))}
                        </section>
                    )}

                    {player_memberships.length > 0 && (
                        <section>
                            <Subheading>Playing</Subheading>
                            <Table className="mt-4">
                                <TableHead>
                                    <TableRow>
                                        <TableHeader>Game</TableHeader>
                                        <TableHeader>Instance</TableHeader>
                                        <TableHeader>Slug</TableHeader>
                                        <TableHeader>Status</TableHeader>
                                        <TableHeader className="text-right">Action</TableHeader>
                                    </TableRow>
                                </TableHead>
                                <TableBody>
                                    {player_memberships.map((m) => (
                                        <TableRow key={m.id}>
                                            <TableCell className="font-medium">
                                                {m.game?.name ?? `Game #${m.game_id}`}
                                            </TableCell>
                                            <TableCell className="font-medium">
                                                {m.game_instance?.name ?? `Instance #${m.game_instance_id}`}
                                            </TableCell>
                                            <TableCell>
                                                <Code>
                                                    {m.game && m.game_instance
                                                        ? `${m.game.slug}/${m.game_instance.slug}`
                                                        : (m.game_instance?.slug ?? '—')}
                                                </Code>
                                            </TableCell>
                                            <TableCell>
                                                <Badge
                                                    color={
                                                        m.status === 'active' && m.game_instance?.status === 'active'
                                                            ? 'emerald'
                                                            : 'zinc'
                                                    }
                                                >
                                                    {m.game_instance?.status === 'archived'
                                                        ? 'Archived'
                                                        : m.status === 'retired'
                                                          ? 'Retired'
                                                          : 'Active'}
                                                </Badge>
                                            </TableCell>
                                            <TableCell className="text-right">
                                                {m.game_instance_id && (
                                                    <Button plain href={`/games/${m.game_instance_id}`}>
                                                        Open
                                                    </Button>
                                                )}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </section>
                    )}
                </div>
            )}
        </AppLayout>
    );
}
