import { Form, Head } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { Divider } from '@/components/catalyst/divider';
import { Description, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import GmLayout from '@/layouts/GmLayout';
import type { GameInstance } from '@/types';

type SettingsProps = {
    game: GameInstance;
};

export default function Settings({ game }: SettingsProps) {
    return (
        <GmLayout game={game}>
            <Head title={`${game.name} · Settings`} />
            <Form action={`/gm/${game.id}/settings`} method="patch" className="max-w-2xl">
                {({ processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>Order deadlines</Subheading>
                                <Text className="mt-1">
                                    Control whether players may still upload orders after a turn&apos;s deadline passes
                                    while the turn remains open.
                                </Text>
                            </div>
                            <div className="space-y-6">
                                <CheckboxField>
                                    <Checkbox
                                        name="accept_late_orders"
                                        value="true"
                                        defaultChecked={game.accept_late_orders}
                                        disabled={game.status !== 'active'}
                                    />
                                    <Label>Accept late orders until the turn is locked</Label>
                                    <Description>
                                        When unchecked, order uploads are rejected automatically once the deadline
                                        passes.
                                    </Description>
                                </CheckboxField>

                                <Field>
                                    <Label>Instance status</Label>
                                    <Select name="status" defaultValue={game.status}>
                                        <option value="active">Active</option>
                                        <option value="archived">Archived</option>
                                    </Select>
                                    <Description>
                                        Archived instances become read-only for gamemasters and players.
                                    </Description>
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex justify-end">
                            <Button type="submit" disabled={processing}>
                                {processing ? 'Saving...' : 'Save settings'}
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </GmLayout>
    );
}
