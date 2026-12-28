import { Form, Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import GmLayout from '@/layouts/GmLayout';
import type { GameInstance } from '@/types';

type Position = {
    id: number;
    identifier: string;
    display_name: string | null;
    status: 'active' | 'retired';
};

type AssignmentHistoryRow = {
    id: number;
    player_name: string;
    player_email: string;
    assigned_at: string;
    ended_at: string | null;
};

type PositionEditProps = {
    game: GameInstance;
    position: Position;
    history: AssignmentHistoryRow[];
};

export default function PositionEdit({ game, position, history }: PositionEditProps) {
    return (
        <GmLayout game={game}>
            <Head title={`${game.name} · Position ${position.identifier}`} />
            <Form action={`/gm/${game.id}/positions/${position.id}`} method="patch" className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>
                                    Position <Code>{position.identifier}</Code>
                                </Subheading>
                                <Text className="mt-1">
                                    Retiring a position ends its current assignment and revokes any pending invitations.
                                </Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Display name</Label>
                                    <Input
                                        name="display_name"
                                        defaultValue={position.display_name ?? ''}
                                        invalid={Boolean(errors.display_name)}
                                    />
                                    {errors.display_name && <ErrorMessage>{errors.display_name}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Status</Label>
                                    <Select name="status" defaultValue={position.status}>
                                        <option value="active">Active</option>
                                        <option value="retired">Retired</option>
                                    </Select>
                                    <Description>
                                        Retired positions cannot receive new orders or invitations.
                                    </Description>
                                    {errors.status && <ErrorMessage>{errors.status}</ErrorMessage>}
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex items-center justify-between">
                            <Button plain href={`/gm/${game.id}/players`}>
                                Back to players
                            </Button>
                            {game.status === 'active' && (
                                <Button type="submit" disabled={processing}>
                                    {processing ? 'Saving...' : 'Save changes'}
                                </Button>
                            )}
                        </div>
                    </>
                )}
            </Form>

            <Divider className="my-10" soft />

            <Subheading>Ownership history</Subheading>
            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Player</TableHeader>
                        <TableHeader>Assigned</TableHeader>
                        <TableHeader>Ended</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {history.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={3} className="text-zinc-500">
                                This position has never been assigned.
                            </TableCell>
                        </TableRow>
                    ) : (
                        history.map((h) => (
                            <TableRow key={h.id}>
                                <TableCell className="font-medium">
                                    {h.player_name} <span className="text-zinc-500">({h.player_email})</span>
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {new Date(h.assigned_at).toLocaleString()}
                                </TableCell>
                                <TableCell>
                                    {h.ended_at ? (
                                        <span className="text-zinc-500">{new Date(h.ended_at).toLocaleString()}</span>
                                    ) : (
                                        <Badge color="emerald">Current</Badge>
                                    )}
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>
        </GmLayout>
    );
}
