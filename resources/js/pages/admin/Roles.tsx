import { Form, Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert, AlertActions, AlertDescription, AlertTitle } from '@/components/catalyst/alert';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Game, Membership, SharedProps, User } from '@/types';

type RolesProps = {
    administrators: User[];
    gamemasters: Membership[];
    active_games: Game[];
};

export default function Roles({ administrators, gamemasters, active_games }: RolesProps) {
    const { auth } = usePage<SharedProps>().props;
    const [revokingAdmin, setRevokingAdmin] = useState<User | null>(null);
    const [revokingGM, setRevokingGM] = useState<Membership | null>(null);

    return (
        <AppLayout title="Roles">
            <Head title="Admin · Roles" />
            <Text>
                Site administrators manage accounts, games, and settings without implicit access to private game files.
            </Text>

            <div className="mt-8 grid gap-10 lg:grid-cols-2">
                <section>
                    <Subheading>Grant site administrator</Subheading>
                    <Form action="/admin/roles/administrators" method="post" resetOnSuccess className="mt-4 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <Field>
                                    <Label>Account email</Label>
                                    <Input
                                        type="email"
                                        name="email"
                                        placeholder="user@example.com"
                                        required
                                        invalid={Boolean(errors.email)}
                                    />
                                    {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
                                </Field>
                                <Button type="submit" disabled={processing}>
                                    {processing ? 'Granting...' : 'Grant administrator'}
                                </Button>
                            </>
                        )}
                    </Form>
                </section>

                <section>
                    <Subheading>Assign gamemaster</Subheading>
                    <Form action="/admin/roles/gamemasters" method="post" resetOnSuccess className="mt-4 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <Field>
                                    <Label>Game</Label>
                                    <Select name="game_id" required>
                                        <option value="">Select an active game...</option>
                                        {active_games.map((g) => (
                                            <option key={g.id} value={g.id}>
                                                {g.name}
                                            </option>
                                        ))}
                                    </Select>
                                    {errors.game_id && <ErrorMessage>{errors.game_id}</ErrorMessage>}
                                </Field>
                                <Field>
                                    <Label>Account email</Label>
                                    <Input
                                        type="email"
                                        name="email"
                                        placeholder="gm@example.com"
                                        required
                                        invalid={Boolean(errors.email)}
                                    />
                                    {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
                                </Field>
                                <Button type="submit" disabled={processing || active_games.length === 0}>
                                    {processing ? 'Assigning...' : 'Assign gamemaster'}
                                </Button>
                            </>
                        )}
                    </Form>
                </section>
            </div>

            <Divider className="my-10" soft />

            <Subheading>Site administrators</Subheading>
            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Name</TableHeader>
                        <TableHeader>Email</TableHeader>
                        <TableHeader>Status</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {administrators.map((admin) => (
                        <TableRow key={admin.id}>
                            <TableCell className="font-medium">{admin.name}</TableCell>
                            <TableCell className="text-zinc-500">{admin.email}</TableCell>
                            <TableCell>
                                {admin.suspended_at ? (
                                    <Badge color="red">Suspended</Badge>
                                ) : (
                                    <Badge color="emerald">Active</Badge>
                                )}
                            </TableCell>
                            <TableCell className="text-right">
                                {auth.user?.id !== admin.id && (
                                    <Button plain onClick={() => setRevokingAdmin(admin)}>
                                        Revoke
                                    </Button>
                                )}
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>

            <Divider className="my-10" soft />

            <Subheading>Active gamemasters</Subheading>
            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Game</TableHeader>
                        <TableHeader>Gamemaster</TableHeader>
                        <TableHeader>Email</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {gamemasters.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={4} className="text-zinc-500">
                                No gamemasters assigned yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        gamemasters.map((gm) => (
                            <TableRow key={gm.id}>
                                <TableCell className="font-medium">{gm.game?.name ?? `Game #${gm.game_id}`}</TableCell>
                                <TableCell>{gm.user?.name ?? `User #${gm.user_id}`}</TableCell>
                                <TableCell className="text-zinc-500">{gm.user?.email ?? '—'}</TableCell>
                                <TableCell className="text-right">
                                    <Button plain onClick={() => setRevokingGM(gm)}>
                                        Revoke
                                    </Button>
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>

            <Alert open={revokingAdmin !== null} onClose={() => setRevokingAdmin(null)}>
                <AlertTitle>Revoke site administrator role?</AlertTitle>
                <AlertDescription>
                    <strong>{revokingAdmin?.name}</strong> ({revokingAdmin?.email}) will lose access to site
                    administration.
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setRevokingAdmin(null)}>
                        Cancel
                    </Button>
                    <Button
                        color="red"
                        onClick={() => {
                            if (!revokingAdmin) return;
                            router.delete(`/admin/roles/administrators/${revokingAdmin.id}`, {
                                onFinish: () => setRevokingAdmin(null),
                            });
                        }}
                    >
                        Revoke administrator
                    </Button>
                </AlertActions>
            </Alert>

            <Alert open={revokingGM !== null} onClose={() => setRevokingGM(null)}>
                <AlertTitle>Revoke gamemaster role?</AlertTitle>
                <AlertDescription>
                    <strong>{revokingGM?.user?.name}</strong> will be retired as a gamemaster for{' '}
                    <strong>{revokingGM?.game?.name}</strong>.
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setRevokingGM(null)}>
                        Cancel
                    </Button>
                    <Button
                        color="red"
                        onClick={() => {
                            if (!revokingGM) return;
                            router.delete(`/admin/roles/gamemasters/${revokingGM.id}`, {
                                onFinish: () => setRevokingGM(null),
                            });
                        }}
                    >
                        Revoke gamemaster
                    </Button>
                </AlertActions>
            </Alert>
        </AppLayout>
    );
}
