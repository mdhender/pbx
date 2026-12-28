import { Form, Head } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';
import GmLayout from '@/layouts/GmLayout';
import type { GameInstance } from '@/types';

type CreateProps = {
    game: GameInstance;
    suggested_label: string;
};

export default function Create({ game, suggested_label }: CreateProps) {
    return (
        <GmLayout game={game}>
            <Head title={`${game.name} · New Turn`} />
            <Form action={`/gm/${game.id}/turns`} method="post" className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>Create draft turn</Subheading>
                                <Text className="mt-1">Draft turns are hidden from players until you open them.</Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Turn label</Label>
                                    <Input
                                        name="label"
                                        defaultValue={suggested_label}
                                        required
                                        invalid={Boolean(errors.label)}
                                    />
                                    {errors.label && <ErrorMessage>{errors.label}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Order deadline (UTC, optional)</Label>
                                    <Input
                                        type="datetime-local"
                                        name="deadline_at"
                                        invalid={Boolean(errors.deadline_at)}
                                    />
                                    <Description>Leave blank for no deadline.</Description>
                                    {errors.deadline_at && <ErrorMessage>{errors.deadline_at}</ErrorMessage>}
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex items-center justify-between">
                            <Button plain href={`/gm/${game.id}/turns`}>
                                Cancel
                            </Button>
                            <Button type="submit" disabled={processing}>
                                {processing ? 'Creating...' : 'Create draft turn'}
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </GmLayout>
    );
}
