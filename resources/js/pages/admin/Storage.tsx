import { Form, Head, router } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/catalyst/button';
import { Dialog, DialogActions, DialogBody, DialogDescription, DialogTitle } from '@/components/catalyst/dialog';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';

type GameStorageRow = {
    id: number;
    game_name: string;
    name: string;
    slug: string;
    used_bytes: number;
    quota_bytes: number;
    custom_quota_mb: number | null;
};

type StorageProps = {
    games: GameStorageRow[];
    total_used_bytes: number;
    default_quota_mb: number;
    retention_days: number;
    purge_eligible_files: number;
    purge_eligible_bytes: number;
};

function formatBytes(n: number): string {
    if (n < 1024) return `${n} B`;
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
    if (n < 1024 * 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(1)} MB`;
    return `${(n / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

export default function Storage({
    games,
    total_used_bytes,
    default_quota_mb,
    retention_days,
    purge_eligible_files,
    purge_eligible_bytes,
}: StorageProps) {
    const [editing, setEditing] = useState<GameStorageRow | null>(null);

    return (
        <AppLayout title="Storage & Quotas">
            <Head title="Admin · Storage" />

            <div className="grid gap-6 sm:grid-cols-3">
                <div className="rounded-xl border border-zinc-950/10 p-5 dark:border-white/10">
                    <Text>Total disk usage</Text>
                    <div className="mt-2 text-2xl font-semibold text-zinc-950 dark:text-white">
                        {formatBytes(total_used_bytes)}
                    </div>
                </div>
                <div className="rounded-xl border border-zinc-950/10 p-5 dark:border-white/10">
                    <Text>Default game quota</Text>
                    <div className="mt-2 text-2xl font-semibold text-zinc-950 dark:text-white">
                        {default_quota_mb} MB
                    </div>
                </div>
                <div className="rounded-xl border border-zinc-950/10 p-5 dark:border-white/10">
                    <Text>Purge eligible ({retention_days}d retention)</Text>
                    <div className="mt-2 text-2xl font-semibold text-zinc-950 dark:text-white">
                        {purge_eligible_files} file(s) ({formatBytes(purge_eligible_bytes)})
                    </div>
                    <div className="mt-3">
                        <Button
                            outline
                            disabled={purge_eligible_files === 0}
                            onClick={() => router.post('/admin/storage/purge')}
                        >
                            Purge expired files
                        </Button>
                    </div>
                </div>
            </div>

            <Divider className="my-8" soft />

            <Subheading>Per-instance quotas</Subheading>
            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Instance</TableHeader>
                        <TableHeader>Slug</TableHeader>
                        <TableHeader>Used</TableHeader>
                        <TableHeader>Quota</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {games.map((g) => (
                        <TableRow key={g.id}>
                            <TableCell className="font-medium">
                                {g.game_name ? `${g.game_name} · ${g.name}` : g.name}
                            </TableCell>
                            <TableCell>
                                <Code>{g.slug}</Code>
                            </TableCell>
                            <TableCell className="text-zinc-500">{formatBytes(g.used_bytes)}</TableCell>
                            <TableCell className="text-zinc-500">
                                {formatBytes(g.quota_bytes)}
                                {g.custom_quota_mb === null && ' (default)'}
                            </TableCell>
                            <TableCell className="text-right">
                                <Button plain onClick={() => setEditing(g)}>
                                    Set quota
                                </Button>
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>

            <Dialog open={editing !== null} onClose={() => setEditing(null)}>
                <DialogTitle>Quota for {editing?.name}</DialogTitle>
                <DialogDescription>
                    Override the default quota ({default_quota_mb} MB), or clear the field to revert to the site
                    default.
                </DialogDescription>
                {editing && (
                    <Form
                        action={`/admin/storage/games/${editing.id}/quota`}
                        method="patch"
                        onSuccess={() => setEditing(null)}
                    >
                        {({ errors, processing }) => (
                            <>
                                <DialogBody>
                                    <Field>
                                        <Label>Quota (MB)</Label>
                                        <Input
                                            type="number"
                                            name="quota_mb"
                                            defaultValue={editing.custom_quota_mb ?? ''}
                                            min={1}
                                            max={1048576}
                                            invalid={Boolean(errors.quota_mb)}
                                        />
                                        <Description>Leave blank to use the site default.</Description>
                                        {errors.quota_mb && <ErrorMessage>{errors.quota_mb}</ErrorMessage>}
                                    </Field>
                                </DialogBody>
                                <DialogActions>
                                    <Button plain onClick={() => setEditing(null)}>
                                        Cancel
                                    </Button>
                                    <Button type="submit" disabled={processing}>
                                        {processing ? 'Saving...' : 'Save quota'}
                                    </Button>
                                </DialogActions>
                            </>
                        )}
                    </Form>
                )}
            </Dialog>
        </AppLayout>
    );
}
