import { Form, Head } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';
import GmLayout from '@/layouts/GmLayout';
import type { GameInstance } from '@/types';

type PositionCreateProps = {
    game: GameInstance;
};

export default function PositionCreate({ game }: PositionCreateProps) {
    return (
        <GmLayout game={game}>
            <Head title={`${game.name} · New Position`} />
            <Form action={`/gm/${game.id}/positions`} method="post" className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>New position</Subheading>
                                <Text className="mt-1">
                                    Use the game engine&apos;s own identifier (e.g. faction number or colony code).
                                </Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Identifier</Label>
                                    <Input
                                        name="identifier"
                                        placeholder="e.g. 104"
                                        required
                                        invalid={Boolean(errors.identifier)}
                                    />
                                    <Description>
                                        Letters, digits, hyphens, and underscores (must start with a letter or digit).
                                    </Description>
                                    {errors.identifier && <ErrorMessage>{errors.identifier}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Display name (optional)</Label>
                                    <Input
                                        name="display_name"
                                        placeholder="e.g. The Free Lords of Westmarch"
                                        invalid={Boolean(errors.display_name)}
                                    />
                                    {errors.display_name && <ErrorMessage>{errors.display_name}</ErrorMessage>}
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex items-center justify-between">
                            <Button plain href={`/gm/${game.id}/players`}>
                                Cancel
                            </Button>
                            <Button type="submit" disabled={processing}>
                                {processing ? 'Creating...' : 'Create position'}
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </GmLayout>
    );
}
