import { Head, router, useForm } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import GmLayout from '@/layouts/GmLayout';
import type { GameFile, GameInstance } from '@/types';

type ContentProps = {
    game: GameInstance;
    resources: GameFile[];
    working: GameFile[];
};

export default function Content({ game, resources, working }: ContentProps) {
    const resForm = useForm<{ files: File[] }>({ files: [] });
    const workForm = useForm<{ files: File[] }>({ files: [] });
    const active = game.status === 'active';

    return (
        <GmLayout game={game}>
            <Head title={`${game.name} · Content`} />

            <section>
                <Subheading>Game resources (visible to players)</Subheading>
                <Text className="mt-1">Rulebooks, maps, and reference files shared with all players.</Text>

                {active && (
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            resForm.post(`/gm/${game.id}/content/resources`, {
                                forceFormData: true,
                                onSuccess: () => resForm.setData('files', []),
                            });
                        }}
                        className="mt-4 flex flex-wrap items-end gap-4"
                    >
                        <Field>
                            <Label>Upload resources</Label>
                            <input
                                type="file"
                                multiple
                                required
                                onChange={(e) => resForm.setData('files', Array.from(e.target.files ?? []))}
                                className="mt-1 block text-sm text-zinc-700 dark:text-zinc-300"
                            />
                            {resForm.errors.files && <ErrorMessage>{resForm.errors.files}</ErrorMessage>}
                        </Field>
                        <Button type="submit" disabled={resForm.processing || resForm.data.files.length === 0}>
                            {resForm.processing ? 'Uploading...' : 'Upload'}
                        </Button>
                    </form>
                )}

                <Table className="mt-4">
                    <TableHead>
                        <TableRow>
                            <TableHeader>Filename</TableHeader>
                            <TableHeader>Version</TableHeader>
                            <TableHeader className="text-right">Actions</TableHeader>
                        </TableRow>
                    </TableHead>
                    <TableBody>
                        {resources.length === 0 ? (
                            <TableRow>
                                <TableCell colSpan={3} className="text-zinc-500">
                                    No resources uploaded yet.
                                </TableCell>
                            </TableRow>
                        ) : (
                            resources.map((f) => (
                                <TableRow key={f.id}>
                                    <TableCell className="font-medium">{f.original_name}</TableCell>
                                    <TableCell className="text-zinc-500">v{f.version}</TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-3">
                                            <a
                                                href={`/gm/${game.id}/files/${f.id}`}
                                                className="text-sm font-medium text-zinc-950 hover:underline dark:text-white"
                                            >
                                                Download
                                            </a>
                                            {active && (
                                                <Button
                                                    plain
                                                    onClick={() =>
                                                        router.delete(`/gm/${game.id}/content/resources/${f.id}`)
                                                    }
                                                >
                                                    Delete
                                                </Button>
                                            )}
                                        </div>
                                    </TableCell>
                                </TableRow>
                            ))
                        )}
                    </TableBody>
                </Table>
            </section>

            <Divider className="my-10" soft />

            <section>
                <Subheading>GM working files (private to gamemasters)</Subheading>
                <Text className="mt-1">Engine state files, notes, and backups never visible to players.</Text>

                {active && (
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            workForm.post(`/gm/${game.id}/content/working`, {
                                forceFormData: true,
                                onSuccess: () => workForm.setData('files', []),
                            });
                        }}
                        className="mt-4 flex flex-wrap items-end gap-4"
                    >
                        <Field>
                            <Label>Upload working files</Label>
                            <input
                                type="file"
                                multiple
                                required
                                onChange={(e) => workForm.setData('files', Array.from(e.target.files ?? []))}
                                className="mt-1 block text-sm text-zinc-700 dark:text-zinc-300"
                            />
                            {workForm.errors.files && <ErrorMessage>{workForm.errors.files}</ErrorMessage>}
                        </Field>
                        <Button type="submit" disabled={workForm.processing || workForm.data.files.length === 0}>
                            {workForm.processing ? 'Uploading...' : 'Upload'}
                        </Button>
                    </form>
                )}

                <Table className="mt-4">
                    <TableHead>
                        <TableRow>
                            <TableHeader>Filename</TableHeader>
                            <TableHeader>Version</TableHeader>
                            <TableHeader className="text-right">Actions</TableHeader>
                        </TableRow>
                    </TableHead>
                    <TableBody>
                        {working.length === 0 ? (
                            <TableRow>
                                <TableCell colSpan={3} className="text-zinc-500">
                                    No working files uploaded yet.
                                </TableCell>
                            </TableRow>
                        ) : (
                            working.map((f) => (
                                <TableRow key={f.id}>
                                    <TableCell className="font-medium">{f.original_name}</TableCell>
                                    <TableCell className="text-zinc-500">v{f.version}</TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-3">
                                            <a
                                                href={`/gm/${game.id}/files/${f.id}`}
                                                className="text-sm font-medium text-zinc-950 hover:underline dark:text-white"
                                            >
                                                Download
                                            </a>
                                            {active && (
                                                <Button
                                                    plain
                                                    onClick={() =>
                                                        router.delete(`/gm/${game.id}/content/working/${f.id}`)
                                                    }
                                                >
                                                    Delete
                                                </Button>
                                            )}
                                        </div>
                                    </TableCell>
                                </TableRow>
                            ))
                        )}
                    </TableBody>
                </Table>
            </section>
        </GmLayout>
    );
}
