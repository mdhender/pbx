import { Form, Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert, AlertActions, AlertDescription, AlertTitle } from '@/components/catalyst/alert';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Dialog, DialogActions, DialogBody, DialogDescription, DialogTitle } from '@/components/catalyst/dialog';
import { Divider } from '@/components/catalyst/divider';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import GmLayout from '@/layouts/GmLayout';
import type { GameInstance, SharedProps } from '@/types';

type PositionRow = {
    id: number;
    identifier: string;
    display_name: string | null;
    status: 'active' | 'retired';
    membership_id: number | null;
    holder_name: string;
    holder_email: string;
};

type PlayerRow = {
    id: number;
    user_id: number;
    name: string;
    email: string;
    status: 'active' | 'retired';
    suspended: boolean;
    positions: string[];
};

type GameInvitationRow = {
    id: number;
    email: string;
    position_id: number | null;
    position_name: string;
    status: 'Pending' | 'Accepted' | 'Expired' | 'Revoked';
    pending: boolean;
    expires_at: string;
};

type PlayersProps = {
    game: GameInstance;
    positions: PositionRow[];
    players: PlayerRow[];
    invitations: GameInvitationRow[];
};

export default function Players({ game, positions, players, invitations }: PlayersProps) {
    const page = usePage<SharedProps>();
    const acceptUrl = page.flash?.accept_url;
    const isActiveGame = game.status === 'active';

    const [assigning, setAssigning] = useState<PositionRow | null>(null);
    const [retiring, setRetiring] = useState<PlayerRow | null>(null);

    const activePlayers = players.filter((p) => p.status === 'active' && !p.suspended);

    return (
        <GmLayout game={game}>
            <Head title={`${game.name} · Players & Positions`} />

            {typeof acceptUrl === 'string' && acceptUrl.length > 0 && (
                <div className="mb-6 rounded-lg border border-amber-300 bg-amber-50 p-4 dark:border-amber-500/30 dark:bg-amber-500/10">
                    <Subheading className="text-amber-950 dark:text-amber-200">
                        One-time player invitation link
                    </Subheading>
                    <Text className="mt-1 text-amber-900 dark:text-amber-200/80">
                        Share this link with the player. It will not be displayed again.
                    </Text>
                    <div className="mt-3 overflow-x-auto rounded-md bg-white px-3 py-2 font-mono text-sm text-zinc-900 ring-1 ring-zinc-950/10 dark:bg-zinc-900 dark:text-zinc-100 dark:ring-white/10">
                        {acceptUrl}
                    </div>
                </div>
            )}

            <div className="flex flex-wrap items-center justify-between gap-4">
                <div>
                    <Subheading>Positions</Subheading>
                    <Text className="mt-1">
                        Orders and private reports belong to positions, so they follow the position if transferred.
                    </Text>
                </div>
                {isActiveGame && (
                    <div className="flex gap-3">
                        <Button outline href={`/gm/${game.id}/positions/create`}>
                            New position
                        </Button>
                        <Button href={`/gm/${game.id}/players/invite`}>Invite player</Button>
                    </div>
                )}
            </div>

            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Identifier</TableHeader>
                        <TableHeader>Name</TableHeader>
                        <TableHeader>Controlled by</TableHeader>
                        <TableHeader>Status</TableHeader>
                        <TableHeader className="text-right">Actions</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {positions.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={5} className="text-zinc-500">
                                No positions created yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        positions.map((pos) => (
                            <TableRow key={pos.id}>
                                <TableCell>
                                    <Code>{pos.identifier}</Code>
                                </TableCell>
                                <TableCell className="font-medium">{pos.display_name || '—'}</TableCell>
                                <TableCell>
                                    {pos.holder_name ? (
                                        <span>
                                            {pos.holder_name}{' '}
                                            <span className="text-zinc-500">({pos.holder_email})</span>
                                        </span>
                                    ) : (
                                        <span className="text-zinc-500">Unassigned</span>
                                    )}
                                </TableCell>
                                <TableCell>
                                    <Badge color={pos.status === 'active' ? 'emerald' : 'zinc'}>
                                        {pos.status === 'active' ? 'Active' : 'Retired'}
                                    </Badge>
                                </TableCell>
                                <TableCell className="text-right">
                                    <div className="flex justify-end gap-2">
                                        {isActiveGame && pos.status === 'active' && (
                                            <Button plain onClick={() => setAssigning(pos)}>
                                                Assign
                                            </Button>
                                        )}
                                        <Button plain href={`/gm/${game.id}/positions/${pos.id}/edit`}>
                                            Edit
                                        </Button>
                                    </div>
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>

            <Divider className="my-10" soft />

            <Subheading>Players</Subheading>
            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Name</TableHeader>
                        <TableHeader>Email</TableHeader>
                        <TableHeader>Current positions</TableHeader>
                        <TableHeader>Status</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {players.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={5} className="text-zinc-500">
                                No players in this game yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        players.map((player) => (
                            <TableRow key={player.id}>
                                <TableCell className="font-medium">{player.name}</TableCell>
                                <TableCell className="text-zinc-500">{player.email}</TableCell>
                                <TableCell className="text-zinc-500">
                                    {player.positions.length > 0 ? player.positions.join(', ') : '—'}
                                </TableCell>
                                <TableCell>
                                    {player.suspended ? (
                                        <Badge color="red">Suspended</Badge>
                                    ) : player.status === 'active' ? (
                                        <Badge color="emerald">Active</Badge>
                                    ) : (
                                        <Badge color="zinc">Retired</Badge>
                                    )}
                                </TableCell>
                                <TableCell className="text-right">
                                    {isActiveGame &&
                                        (player.status === 'active' ? (
                                            <Button plain onClick={() => setRetiring(player)}>
                                                Retire
                                            </Button>
                                        ) : (
                                            !player.suspended && (
                                                <Button
                                                    plain
                                                    onClick={() =>
                                                        router.delete(`/gm/${game.id}/players/${player.id}/retire`)
                                                    }
                                                >
                                                    Reactivate
                                                </Button>
                                            )
                                        ))}
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>

            <Divider className="my-10" soft />

            <Subheading>Invitations</Subheading>
            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Email</TableHeader>
                        <TableHeader>Position</TableHeader>
                        <TableHeader>Status</TableHeader>
                        <TableHeader>Expires</TableHeader>
                        <TableHeader className="text-right">Actions</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {invitations.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={5} className="text-zinc-500">
                                No invitations sent for this game yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        invitations.map((inv) => (
                            <TableRow key={inv.id}>
                                <TableCell className="font-medium">{inv.email}</TableCell>
                                <TableCell className="text-zinc-500">{inv.position_name}</TableCell>
                                <TableCell>
                                    <Badge
                                        color={
                                            inv.status === 'Pending'
                                                ? 'blue'
                                                : inv.status === 'Accepted'
                                                  ? 'emerald'
                                                  : 'zinc'
                                        }
                                    >
                                        {inv.status}
                                    </Badge>
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {new Date(inv.expires_at).toLocaleDateString()}
                                </TableCell>
                                <TableCell className="text-right">
                                    <div className="flex justify-end gap-2">
                                        {isActiveGame && inv.status !== 'Accepted' && (
                                            <Button
                                                plain
                                                onClick={() =>
                                                    router.post(`/gm/${game.id}/invitations/${inv.id}/reissue`)
                                                }
                                            >
                                                Reissue
                                            </Button>
                                        )}
                                        {inv.pending && (
                                            <Button
                                                plain
                                                onClick={() => router.delete(`/gm/${game.id}/invitations/${inv.id}`)}
                                            >
                                                Revoke
                                            </Button>
                                        )}
                                    </div>
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>

            <Dialog open={assigning !== null} onClose={() => setAssigning(null)}>
                <DialogTitle>Assign position {assigning?.identifier}</DialogTitle>
                <DialogDescription>
                    Transfer control to an active player or leave the position unassigned. Ownership history is
                    preserved.
                </DialogDescription>
                {assigning && (
                    <Form
                        action={`/gm/${game.id}/positions/${assigning.id}/assignment`}
                        method="put"
                        onSuccess={() => setAssigning(null)}
                    >
                        {({ errors, processing }) => (
                            <>
                                <DialogBody>
                                    <Field>
                                        <Label>Player</Label>
                                        <Select name="membership_id" defaultValue={assigning.membership_id ?? 0}>
                                            <option value={0}>Unassigned</option>
                                            {activePlayers.map((p) => (
                                                <option key={p.id} value={p.id}>
                                                    {p.name} ({p.email})
                                                </option>
                                            ))}
                                        </Select>
                                        {errors.membership_id && <ErrorMessage>{errors.membership_id}</ErrorMessage>}
                                    </Field>
                                </DialogBody>
                                <DialogActions>
                                    <Button plain onClick={() => setAssigning(null)}>
                                        Cancel
                                    </Button>
                                    <Button type="submit" disabled={processing}>
                                        {processing ? 'Updating...' : 'Save assignment'}
                                    </Button>
                                </DialogActions>
                            </>
                        )}
                    </Form>
                )}
            </Dialog>

            <Alert open={retiring !== null} onClose={() => setRetiring(null)}>
                <AlertTitle>Retire {retiring?.name}?</AlertTitle>
                <AlertDescription>
                    Their current position assignments will end immediately. They will retain read-only access to their
                    historical turns and reports.
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setRetiring(null)}>
                        Cancel
                    </Button>
                    <Button
                        color="red"
                        onClick={() => {
                            if (!retiring) return;
                            router.post(
                                `/gm/${game.id}/players/${retiring.id}/retire`,
                                {},
                                {
                                    onFinish: () => setRetiring(null),
                                },
                            );
                        }}
                    >
                        Retire player
                    </Button>
                </AlertActions>
            </Alert>
        </GmLayout>
    );
}
