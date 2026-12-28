import { Form, Head, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Alert, AlertActions, AlertDescription, AlertTitle } from '@/components/catalyst/alert';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { Dialog, DialogActions, DialogBody, DialogDescription, DialogTitle } from '@/components/catalyst/dialog';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import { Textarea } from '@/components/catalyst/textarea';
import GmLayout from '@/layouts/GmLayout';
import type { GameFile, GameInstance, Position, Turn } from '@/types';

type ShowProps = {
    game: GameInstance;
    turn: Turn;
    has_other_open_turn: boolean;
    next_label: string;
    orders: GameFile[];
    reports: GameFile[];
    positions: Position[];
};

function toDateTimeLocal(iso: string | null): string {
    if (!iso) return '';
    return new Date(iso).toISOString().slice(0, 16);
}

export default function Show({ game, turn, has_other_open_turn, next_label, orders, reports, positions }: ShowProps) {
    const [lockOpen, setLockOpen] = useState(false);
    const [reopenOpen, setReopenOpen] = useState(false);
    const [publishOpen, setPublishOpen] = useState(false);
    const [archiveOpen, setArchiveOpen] = useState(false);
    const [importZipOpen, setImportZipOpen] = useState(false);
    const [stageOpen, setStageOpen] = useState(false);
    const [correcting, setCorrecting] = useState<GameFile | null>(null);
    const [openNext, setOpenNext] = useState(true);

    const zipForm = useForm<{ archive: File | null }>({ archive: null });
    const stageForm = useForm<{ category: string; position_id: number; files: File[] }>({
        category: 'private_report',
        position_id: positions[0]?.id ?? 0,
        files: [],
    });
    const correctForm = useForm<{ reason: string; file: File | null }>({ reason: '', file: null });

    const editable = game.status === 'active' && (turn.state === 'draft' || turn.state === 'open');
    const isLocked = game.status === 'active' && turn.state === 'locked';
    const isPublished = game.status === 'active' && turn.state === 'published';

    return (
        <GmLayout game={game}>
            <Head title={`${game.name} · Turn ${turn.label}`} />

            <div className="flex flex-wrap items-center justify-between gap-4">
                <div className="flex items-center gap-3">
                    <Subheading>Turn {turn.label}</Subheading>
                    <Badge
                        color={
                            turn.state === 'open'
                                ? 'emerald'
                                : turn.state === 'locked'
                                  ? 'amber'
                                  : turn.state === 'published'
                                    ? 'blue'
                                    : 'zinc'
                        }
                    >
                        {turn.state}
                    </Badge>
                </div>

                {game.status === 'active' && (
                    <div className="flex flex-wrap gap-3">
                        {turn.state === 'draft' && (
                            <Button
                                disabled={has_other_open_turn}
                                onClick={() => router.post(`/gm/${game.id}/turns/${turn.id}/open`)}
                            >
                                Open turn
                            </Button>
                        )}
                        {turn.state === 'open' && <Button onClick={() => setLockOpen(true)}>Lock turn</Button>}
                        {turn.state === 'locked' && (
                            <>
                                <Button outline disabled={has_other_open_turn} onClick={() => setReopenOpen(true)}>
                                    Reopen turn
                                </Button>
                                <Button onClick={() => setPublishOpen(true)}>Publish results</Button>
                            </>
                        )}
                        {turn.state === 'published' && (
                            <Button outline onClick={() => setArchiveOpen(true)}>
                                Archive turn
                            </Button>
                        )}
                    </div>
                )}
            </div>

            {has_other_open_turn && (turn.state === 'draft' || turn.state === 'locked') && (
                <Text className="mt-3 text-amber-700 dark:text-amber-300">
                    Another turn is currently open in this game. Lock it before opening or reopening this turn.
                </Text>
            )}

            <Divider className="my-8" soft />

            <div className="flex flex-wrap items-center justify-between gap-4">
                <Subheading>Submitted orders ({orders.length})</Subheading>
                {orders.length > 0 && (
                    <a
                        href={`/gm/${game.id}/turns/${turn.id}/export/download`}
                        className="inline-flex items-center rounded-lg border border-zinc-950/10 px-3 py-1.5 text-sm font-medium text-zinc-950 hover:bg-zinc-950/5 dark:border-white/15 dark:text-white dark:hover:bg-white/5"
                    >
                        Export orders ZIP
                    </a>
                )}
            </div>

            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Position</TableHeader>
                        <TableHeader>Filename</TableHeader>
                        <TableHeader>Version</TableHeader>
                        <TableHeader>Locked</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {orders.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={5} className="text-zinc-500">
                                No orders submitted for this turn yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        orders.map((order) => (
                            <TableRow key={order.id}>
                                <TableCell>
                                    <Code>{order.position?.identifier ?? '—'}</Code>
                                </TableCell>
                                <TableCell className="font-medium">{order.original_name}</TableCell>
                                <TableCell className="text-zinc-500">v{order.version}</TableCell>
                                <TableCell>
                                    {order.present_at_lock ? (
                                        <Badge color="emerald">Frozen</Badge>
                                    ) : (
                                        <Badge color="zinc">Pending</Badge>
                                    )}
                                </TableCell>
                                <TableCell className="text-right">
                                    <a
                                        href={`/gm/${game.id}/files/${order.id}`}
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

            <Divider className="my-10" soft />

            <div className="flex flex-wrap items-center justify-between gap-4">
                <Subheading>Reports ({reports.length})</Subheading>
                {isLocked && (
                    <div className="flex gap-3">
                        <Button outline onClick={() => setStageOpen(true)}>
                            Stage file
                        </Button>
                        <Button onClick={() => setImportZipOpen(true)}>Import reports ZIP</Button>
                    </div>
                )}
            </div>

            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Type</TableHeader>
                        <TableHeader>Filename</TableHeader>
                        <TableHeader>Version</TableHeader>
                        <TableHeader>Visibility</TableHeader>
                        <TableHeader className="text-right">Actions</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {reports.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={5} className="text-zinc-500">
                                {isLocked
                                    ? 'Stage individual files or import a report ZIP before publishing.'
                                    : 'No reports attached to this turn.'}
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
                                <TableCell className="font-medium">{rep.original_name}</TableCell>
                                <TableCell className="text-zinc-500">v{rep.version}</TableCell>
                                <TableCell>
                                    {rep.published_at ? (
                                        <Badge color="emerald">Published</Badge>
                                    ) : (
                                        <Badge color="amber">Staged</Badge>
                                    )}
                                </TableCell>
                                <TableCell className="text-right">
                                    <div className="flex justify-end gap-3">
                                        <a
                                            href={`/gm/${game.id}/files/${rep.id}`}
                                            className="text-sm font-medium text-zinc-950 hover:underline dark:text-white"
                                        >
                                            Download
                                        </a>
                                        {isLocked && !rep.published_at && (
                                            <Button
                                                plain
                                                onClick={() =>
                                                    router.delete(`/gm/${game.id}/turns/${turn.id}/staged/${rep.id}`)
                                                }
                                            >
                                                Remove
                                            </Button>
                                        )}
                                        {isPublished && rep.published_at && (
                                            <Button plain onClick={() => setCorrecting(rep)}>
                                                Correct
                                            </Button>
                                        )}
                                    </div>
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>

            <Divider className="my-10" soft />

            <Form action={`/gm/${game.id}/turns/${turn.id}`} method="patch" className="max-w-2xl">
                {({ errors, processing }) => (
                    <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                        <div>
                            <Subheading>Turn details</Subheading>
                            <Text className="mt-1">
                                {editable
                                    ? 'Label and deadline can be edited while the turn is draft or open.'
                                    : 'Locked, published, and archived turns are read-only.'}
                            </Text>
                        </div>
                        <div className="space-y-6">
                            <Field disabled={!editable}>
                                <Label>Turn label</Label>
                                <Input
                                    name="label"
                                    defaultValue={turn.label}
                                    required
                                    invalid={Boolean(errors.label)}
                                />
                                {errors.label && <ErrorMessage>{errors.label}</ErrorMessage>}
                            </Field>

                            <Field disabled={!editable}>
                                <Label>Deadline (UTC)</Label>
                                <Input
                                    type="datetime-local"
                                    name="deadline_at"
                                    defaultValue={toDateTimeLocal(turn.deadline_at)}
                                    invalid={Boolean(errors.deadline_at)}
                                />
                                <Description>Clear the field to remove the deadline.</Description>
                                {errors.deadline_at && <ErrorMessage>{errors.deadline_at}</ErrorMessage>}
                            </Field>

                            {editable && (
                                <div className="flex justify-end">
                                    <Button type="submit" disabled={processing}>
                                        {processing ? 'Saving...' : 'Save turn'}
                                    </Button>
                                </div>
                            )}
                        </div>
                    </section>
                )}
            </Form>

            <Alert open={lockOpen} onClose={setLockOpen}>
                <AlertTitle>Lock Turn {turn.label}?</AlertTitle>
                <AlertDescription>
                    Player order submissions and deletions will be frozen so you can export orders and run the turn.
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setLockOpen(false)}>
                        Cancel
                    </Button>
                    <Button
                        onClick={() =>
                            router.post(
                                `/gm/${game.id}/turns/${turn.id}/lock`,
                                {},
                                {
                                    onFinish: () => setLockOpen(false),
                                },
                            )
                        }
                    >
                        Lock turn
                    </Button>
                </AlertActions>
            </Alert>

            <Dialog open={reopenOpen} onClose={setReopenOpen}>
                <DialogTitle>Reopen Turn {turn.label}</DialogTitle>
                <DialogDescription>
                    Reopening a locked turn allows players to submit or edit orders again. This action is recorded in
                    the audit log.
                </DialogDescription>
                <Form
                    action={`/gm/${game.id}/turns/${turn.id}/reopen`}
                    method="post"
                    onSuccess={() => setReopenOpen(false)}
                >
                    {({ errors, processing }) => (
                        <>
                            <DialogBody>
                                <Field>
                                    <Label>Reason for reopening</Label>
                                    <Textarea
                                        name="reason"
                                        rows={3}
                                        required
                                        placeholder="Explain why the turn is being reopened..."
                                        invalid={Boolean(errors.reason)}
                                    />
                                    {errors.reason && <ErrorMessage>{errors.reason}</ErrorMessage>}
                                </Field>
                            </DialogBody>
                            <DialogActions>
                                <Button plain onClick={() => setReopenOpen(false)}>
                                    Cancel
                                </Button>
                                <Button type="submit" color="amber" disabled={processing}>
                                    {processing ? 'Reopening...' : 'Reopen turn'}
                                </Button>
                            </DialogActions>
                        </>
                    )}
                </Form>
            </Dialog>

            <Dialog open={publishOpen} onClose={setPublishOpen}>
                <DialogTitle>Publish Turn {turn.label}</DialogTitle>
                <DialogDescription>
                    Make staged reports visible to players. Optionally open the next turn atomically.
                </DialogDescription>
                <Form
                    action={`/gm/${game.id}/turns/${turn.id}/publish`}
                    method="post"
                    onSuccess={() => setPublishOpen(false)}
                >
                    {({ errors, processing }) => (
                        <>
                            <DialogBody className="space-y-5">
                                <CheckboxField>
                                    <Checkbox
                                        name="open_next"
                                        value="true"
                                        checked={openNext}
                                        onChange={setOpenNext}
                                        disabled={has_other_open_turn}
                                    />
                                    <Label>Publish and immediately open next turn</Label>
                                </CheckboxField>

                                {openNext && !has_other_open_turn && (
                                    <>
                                        <Field>
                                            <Label>Next turn label</Label>
                                            <Input
                                                name="next_label"
                                                defaultValue={next_label}
                                                invalid={Boolean(errors.next_label)}
                                            />
                                            {errors.next_label && <ErrorMessage>{errors.next_label}</ErrorMessage>}
                                        </Field>
                                        <Field>
                                            <Label>Next turn deadline (UTC, optional)</Label>
                                            <Input
                                                type="datetime-local"
                                                name="next_deadline_at"
                                                invalid={Boolean(errors.next_deadline_at)}
                                            />
                                            {errors.next_deadline_at && (
                                                <ErrorMessage>{errors.next_deadline_at}</ErrorMessage>
                                            )}
                                        </Field>
                                    </>
                                )}
                            </DialogBody>
                            <DialogActions>
                                <Button plain onClick={() => setPublishOpen(false)}>
                                    Cancel
                                </Button>
                                <Button type="submit" disabled={processing}>
                                    {processing ? 'Publishing...' : 'Publish turn'}
                                </Button>
                            </DialogActions>
                        </>
                    )}
                </Form>
            </Dialog>

            <Alert open={archiveOpen} onClose={setArchiveOpen}>
                <AlertTitle>Archive Turn {turn.label}?</AlertTitle>
                <AlertDescription>
                    Archived turns remain readable in turn history, but no further corrections can be published.
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setArchiveOpen(false)}>
                        Cancel
                    </Button>
                    <Button
                        onClick={() =>
                            router.post(
                                `/gm/${game.id}/turns/${turn.id}/archive`,
                                {},
                                {
                                    onFinish: () => setArchiveOpen(false),
                                },
                            )
                        }
                    >
                        Archive turn
                    </Button>
                </AlertActions>
            </Alert>

            <Dialog open={importZipOpen} onClose={setImportZipOpen}>
                <DialogTitle>Import reports ZIP</DialogTitle>
                <DialogDescription>
                    Upload a ZIP archive with <Code>private/&lt;position&gt;/&lt;file&gt;</Code> and/or{' '}
                    <Code>shared/&lt;file&gt;</Code> entries.
                </DialogDescription>
                <form
                    onSubmit={(e) => {
                        e.preventDefault();
                        zipForm.post(`/gm/${game.id}/turns/${turn.id}/import/zip`, {
                            forceFormData: true,
                            onSuccess: () => {
                                zipForm.reset();
                                setImportZipOpen(false);
                            },
                        });
                    }}
                >
                    <DialogBody>
                        <Field>
                            <Label>ZIP archive</Label>
                            <input
                                type="file"
                                accept=".zip,application/zip"
                                required
                                onChange={(e) => zipForm.setData('archive', e.target.files?.[0] ?? null)}
                                className="mt-2 block w-full text-sm text-zinc-700 dark:text-zinc-300"
                            />
                            {zipForm.errors.archive && <ErrorMessage>{zipForm.errors.archive}</ErrorMessage>}
                        </Field>
                    </DialogBody>
                    <DialogActions>
                        <Button plain onClick={() => setImportZipOpen(false)}>
                            Cancel
                        </Button>
                        <Button type="submit" disabled={zipForm.processing || !zipForm.data.archive}>
                            {zipForm.processing ? 'Importing...' : 'Import ZIP'}
                        </Button>
                    </DialogActions>
                </form>
            </Dialog>

            <Dialog open={stageOpen} onClose={setStageOpen}>
                <DialogTitle>Stage report files</DialogTitle>
                <DialogDescription>
                    Staged reports remain hidden from players until you publish the turn.
                </DialogDescription>
                <form
                    onSubmit={(e) => {
                        e.preventDefault();
                        stageForm.post(`/gm/${game.id}/turns/${turn.id}/staged`, {
                            forceFormData: true,
                            onSuccess: () => {
                                stageForm.setData('files', []);
                                setStageOpen(false);
                            },
                        });
                    }}
                >
                    <DialogBody className="space-y-4">
                        <Field>
                            <Label>Report type</Label>
                            <Select
                                value={stageForm.data.category}
                                onChange={(e) => stageForm.setData('category', e.target.value)}
                            >
                                <option value="private_report">Private report (for one position)</option>
                                <option value="shared_report">Shared report (visible to all players)</option>
                            </Select>
                        </Field>

                        {stageForm.data.category === 'private_report' && (
                            <Field>
                                <Label>Recipient position</Label>
                                <Select
                                    value={stageForm.data.position_id}
                                    onChange={(e) => stageForm.setData('position_id', Number(e.target.value))}
                                >
                                    {positions.map((p) => (
                                        <option key={p.id} value={p.id}>
                                            {p.identifier}
                                            {p.display_name ? ` — ${p.display_name}` : ''}
                                        </option>
                                    ))}
                                </Select>
                                {stageForm.errors.position_id && (
                                    <ErrorMessage>{stageForm.errors.position_id}</ErrorMessage>
                                )}
                            </Field>
                        )}

                        <Field>
                            <Label>Files</Label>
                            <input
                                type="file"
                                multiple
                                required
                                onChange={(e) => stageForm.setData('files', Array.from(e.target.files ?? []))}
                                className="mt-2 block w-full text-sm text-zinc-700 dark:text-zinc-300"
                            />
                            {stageForm.errors.files && <ErrorMessage>{stageForm.errors.files}</ErrorMessage>}
                        </Field>
                    </DialogBody>
                    <DialogActions>
                        <Button plain onClick={() => setStageOpen(false)}>
                            Cancel
                        </Button>
                        <Button type="submit" disabled={stageForm.processing || stageForm.data.files.length === 0}>
                            {stageForm.processing ? 'Staging...' : 'Stage files'}
                        </Button>
                    </DialogActions>
                </form>
            </Dialog>

            <Dialog open={correcting !== null} onClose={() => setCorrecting(null)}>
                <DialogTitle>Publish corrected report</DialogTitle>
                <DialogDescription>
                    Replace <strong>{correcting?.original_name}</strong> with a new published version (v
                    {(correcting?.version ?? 1) + 1}).
                </DialogDescription>
                {correcting && (
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            correctForm.post(`/gm/${game.id}/turns/${turn.id}/reports/${correcting.id}/correct`, {
                                forceFormData: true,
                                onSuccess: () => {
                                    correctForm.reset();
                                    setCorrecting(null);
                                },
                            });
                        }}
                    >
                        <DialogBody className="space-y-4">
                            <Field>
                                <Label>Replacement file</Label>
                                <input
                                    type="file"
                                    required
                                    onChange={(e) => correctForm.setData('file', e.target.files?.[0] ?? null)}
                                    className="mt-2 block w-full text-sm text-zinc-700 dark:text-zinc-300"
                                />
                                {correctForm.errors.file && <ErrorMessage>{correctForm.errors.file}</ErrorMessage>}
                            </Field>
                            <Field>
                                <Label>Reason for correction</Label>
                                <Textarea
                                    rows={3}
                                    required
                                    value={correctForm.data.reason}
                                    onChange={(e) => correctForm.setData('reason', e.target.value)}
                                    invalid={Boolean(correctForm.errors.reason)}
                                />
                                {correctForm.errors.reason && <ErrorMessage>{correctForm.errors.reason}</ErrorMessage>}
                            </Field>
                        </DialogBody>
                        <DialogActions>
                            <Button plain onClick={() => setCorrecting(null)}>
                                Cancel
                            </Button>
                            <Button type="submit" disabled={correctForm.processing || !correctForm.data.file}>
                                {correctForm.processing ? 'Publishing...' : 'Publish correction'}
                            </Button>
                        </DialogActions>
                    </form>
                )}
            </Dialog>
        </GmLayout>
    );
}
