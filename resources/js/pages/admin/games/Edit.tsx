import { Form, Head } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Game } from '@/types';

type EditProps = {
    game: Game;
};

export default function Edit({ game }: EditProps) {
    return (
        <AppLayout title={`Edit Game: ${game.name}`}>
            <Head title={`Edit ${game.name}`} />
            <Form action={`/admin/games/${game.id}`} method="patch" className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>Game configuration</Subheading>
                                <Text className="mt-1">
                                    Archived games become read-only for gamemasters and players.
                                </Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Game name</Label>
                                    <Input
                                        name="name"
                                        defaultValue={game.name}
                                        required
                                        invalid={Boolean(errors.name)}
                                    />
                                    {errors.name && <ErrorMessage>{errors.name}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Slug</Label>
                                    <Input
                                        name="slug"
                                        defaultValue={game.slug}
                                        required
                                        invalid={Boolean(errors.slug)}
                                    />
                                    <Description>Lowercase letters, digits, and hyphens only.</Description>
                                    {errors.slug && <ErrorMessage>{errors.slug}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Status</Label>
                                    <Select name="status" defaultValue={game.status}>
                                        <option value="active">Active</option>
                                        <option value="archived">Archived</option>
                                    </Select>
                                    {errors.status && <ErrorMessage>{errors.status}</ErrorMessage>}
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex items-center justify-between">
                            <Button plain href="/admin/games">
                                Back to games
                            </Button>
                            <Button type="submit" disabled={processing}>
                                {processing ? 'Saving...' : 'Save changes'}
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
