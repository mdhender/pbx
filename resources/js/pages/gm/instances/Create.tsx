import { Form, Head } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Game } from '@/types';

type CreateInstanceProps = {
    game: Game;
};

export default function Create({ game }: CreateInstanceProps) {
    return (
        <AppLayout title={`Create ${game.name} Instance`}>
            <Head title={`${game.name} · Create Instance`} />
            <Form action={`/gm/games/${game.id}/instances`} method="post" className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>Instance identity</Subheading>
                                <Text className="mt-1">
                                    Each instance of {game.name} has its own independent turns, players, positions, and
                                    files.
                                </Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Instance name</Label>
                                    <Input name="name" placeholder="e.g. G1" required invalid={Boolean(errors.name)} />
                                    {errors.name && <ErrorMessage>{errors.name}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Slug</Label>
                                    <Input name="slug" placeholder="e.g. g1" required invalid={Boolean(errors.slug)} />
                                    <Description>
                                        Lowercase letters, digits, and hyphens only. Unique within {game.name}.
                                    </Description>
                                    {errors.slug && <ErrorMessage>{errors.slug}</ErrorMessage>}
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex items-center justify-between">
                            <Button plain href="/dashboard">
                                Cancel
                            </Button>
                            <Button type="submit" disabled={processing}>
                                {processing ? 'Creating...' : 'Create instance'}
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
