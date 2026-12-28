import { Head, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Alert, AlertActions, AlertDescription, AlertTitle } from '@/components/catalyst/alert';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { GameFile, GameInstance, Membership, Position, Turn } from '@/types';

type ShowProps = {
    game: GameInstance;
    membership: Membership;
    positions: Position[];
    current_turn: Turn | null;
    latest_published_turn: Turn | null;
    orders: GameFile[];
    reports: GameFile[];
    accepting_orders: boolean;
};

function formatBytes(n: number): string {
    if (n < 1024) return `${n} B`;
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
    return `${(n / (1024 * 1024)).toFixed(1)} MB`;
}

export default function Show({
    game,
    membership,
    positions,
    current_turn,
    latest_published_turn,
    orders,
    reports,
    accepting_orders,
}: ShowProps) {
    const [deleting, setDeleting] = useState<GameFile | null>(null);
    const uploadForm = useForm<{ position_id: number; files: File[] }>({
        position_id: positions[0]?.id ?? 0,
        files: [],
    });

    function submitOrders(e: React.FormEvent) {
        e.preventDefault();
        uploadForm.post(`/games/${game.id}/orders`, {
            forceFormData: true,
            onSuccess: () => uploadForm.setData('files', []),
        });
    }

    const displayTitle = game.game ? `${game.game.name} · ${game.name}` : game.name;

    return (
        <AppLayout>
            <Head title={displayTitle} />
            <div className="flex flex-wrap items-center justify-between gap-4">
                <div className="flex flex-wrap items-center gap-3">
                    <Heading>{displayTitle}</Heading>
                    <Badge color="blue">Player</Badge>
                    {membership.status === 'retired' && <Badge color="zinc">Retired (Read-only)</Badge>}
                    {game.status === 'archived' && <Badge color="zinc">Archived</Badge>}
                </div>
                <div className="flex gap-3">
                    <Button outline href={`/games/${game.id}/history`}>
                        History
                    </Button>
                    <Button outline href={`/games/${game.id}/resources`}>
                        Resources
                    </Button>
                </div>
            </div>

            <div className="mt-6 rounded-xl border border-zinc-950/10 p-5 dark:border-white/10">
                <Subheading>Current turn</Subheading>
                {current_turn ? (
                    <div className="mt-2 flex flex-wrap items-center gap-3">
                        <span className="text-lg font-medium text-zinc-950 dark:text-white">
                            Turn {current_turn.label}
                        </span>
                        <Badge color={current_turn.state === 'open' ? 'emerald' : 'zinc'}>{current_turn.state}</Badge>
                        {current_turn.deadline_at && (
                            <Text>Deadline: {new Date(current_turn.deadline_at).toUTCString()}</Text>
                        )}
                        {accepting_orders && <Badge color="blue">Accepting orders</Badge>}
                    </div>
                ) : (
                    <Text className="mt-2">No turns have been opened in this game yet.</Text>
                )}
            </div>

            {accepting_orders && positions.length > 0 && (
                <>
                    <Divider className="my-8" soft />
                    <form onSubmit={submitOrders} className="max-w-2xl space-y-5">
                        <Subheading>Upload orders</Subheading>
                        <Field>
                            <Label>Position</Label>
                            <Select
                                value={uploadForm.data.position_id}
                                onChange={(e) => uploadForm.setData('position_id', Number(e.target.value))}
                            >
                                {positions.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        {p.identifier}
                                        {p.display_name ? ` — ${p.display_name}` : ''}
                                    </option>
                                ))}
                            </Select>
                            {uploadForm.errors.position_id && (
                                <ErrorMessage>{uploadForm.errors.position_id}</ErrorMessage>
                            )}
                        </Field>

                        <Field>
                            <Label>Order files</Label>
                            <input
                                type="file"
                                multiple
                                required
                                onChange={(e) => uploadForm.setData('files', Array.from(e.target.files ?? []))}
                                className="mt-2 block w-full text-sm text-zinc-700 file:mr-4 file:rounded-lg file:border-0 file:bg-zinc-900 file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-white dark:text-zinc-300 dark:file:bg-white dark:file:text-zinc-900"
                            />
                            {uploadForm.errors.files && <ErrorMessage>{uploadForm.errors.files}</ErrorMessage>}
                        </Field>

                        <Button type="submit" disabled={uploadForm.processing || uploadForm.data.files.length === 0}>
                            {uploadForm.processing ? 'Uploading...' : 'Upload orders'}
                        </Button>
                    </form>
                </>
            )}

            {orders.length > 0 && (
                <>
                    <Divider className="my-8" soft />
                    <Subheading>Submitted orders (Turn {current_turn?.label})</Subheading>
                    <Table className="mt-4">
                        <TableHead>
                            <TableRow>
                                <TableHeader>Position</TableHeader>
                                <TableHeader>Filename</TableHeader>
                                <TableHeader>Version</TableHeader>
                                <TableHeader>Size</TableHeader>
                                <TableHeader className="text-right">Actions</TableHeader>
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {orders.map((order) => (
                                <TableRow key={order.id}>
                                    <TableCell>
                                        <Code>{order.position?.identifier ?? '—'}</Code>
                                    </TableCell>
                                    <TableCell className="font-medium">{order.original_name}</TableCell>
                                    <TableCell className="text-zinc-500">v{order.version}</TableCell>
                                    <TableCell className="text-zinc-500">{formatBytes(order.size_bytes)}</TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-3">
                                            <a
                                                href={`/games/${game.id}/orders/${order.id}`}
                                                className="text-sm font-medium text-zinc-950 hover:underline dark:text-white"
                                            >
                                                Download
                                            </a>
                                            {accepting_orders && (
                                                <Button plain onClick={() => setDeleting(order)}>
                                                    Delete
                                                </Button>
                                            )}
                                        </div>
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </>
            )}

            {latest_published_turn && (
                <>
                    <Divider className="my-8" soft />
                    <Subheading>Latest published reports (Turn {latest_published_turn.label})</Subheading>
                    <Table className="mt-4">
                        <TableHead>
                            <TableRow>
                                <TableHeader>Type</TableHeader>
                                <TableHeader>Filename</TableHeader>
                                <TableHeader>Size</TableHeader>
                                <TableHeader className="text-right">Action</TableHeader>
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {reports.length === 0 ? (
                                <TableRow>
                                    <TableCell colSpan={4} className="text-zinc-500">
                                        No reports available for this turn.
                                    </TableCell>
                                </TableRow>
                            ) : (
                                reports.map((rep) => (
                                    <TableRow key={rep.id}>
                                        <TableCell>
                                            <Badge color={rep.category === 'shared_report' ? 'blue' : 'purple'}>
                                                {rep.category === 'shared_report'
                                                    ? 'Shared'
                                                    : `Private (${rep.position?.identifier ?? ''})`}
                                            </Badge>
                                        </TableCell>
                                        <TableCell className="font-medium">
                                            {rep.original_name}
                                            {rep.version > 1 && (
                                                <Badge color="amber" className="ml-2">
                                                    v{rep.version}
                                                </Badge>
                                            )}
                                        </TableCell>
                                        <TableCell className="text-zinc-500">{formatBytes(rep.size_bytes)}</TableCell>
                                        <TableCell className="text-right">
                                            <a
                                                href={`/games/${game.id}/reports/${rep.id}`}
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
                </>
            )}

            <Alert open={deleting !== null} onClose={() => setDeleting(null)}>
                <AlertTitle>Remove order file?</AlertTitle>
                <AlertDescription>
                    Remove <strong>{deleting?.original_name}</strong> from your current turn submission?
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setDeleting(null)}>
                        Cancel
                    </Button>
                    <Button
                        color="red"
                        onClick={() => {
                            if (!deleting) return;
                            router.delete(`/games/${game.id}/orders/${deleting.id}`, {
                                onFinish: () => setDeleting(null),
                            });
                        }}
                    >
                        Remove order
                    </Button>
                </AlertActions>
            </Alert>
        </AppLayout>
    );
}
