import { Form, Head } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/catalyst/button';
import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import GmLayout from '@/layouts/GmLayout';
import type { GameInstance } from '@/types';

type UnassignedPosition = {
    id: number;
    identifier: string;
    display_name: string | null;
};

type InviteProps = {
    game: GameInstance;
    unassigned_positions: UnassignedPosition[];
    default_days: number;
};

export default function Invite({ game, unassigned_positions, default_days }: InviteProps) {
    const [mode, setMode] = useState<'existing' | 'new'>(unassigned_positions.length > 0 ? 'existing' : 'new');

    return (
        <GmLayout game={game}>
            <Head title={`${game.name} · Invite Player`} />
            <Form action={`/gm/${game.id}/players/invite`} method="post" className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>Invite a player</Subheading>
                                <Text className="mt-1">
                                    Every player invitation grants control of a specific position on acceptance.
                                </Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Player email</Label>
                                    <Input
                                        type="email"
                                        name="email"
                                        required
                                        placeholder="player@example.com"
                                        invalid={Boolean(errors.email)}
                                    />
                                    {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
                                </Field>

                                {unassigned_positions.length > 0 && (
                                    <div className="flex gap-3">
                                        {mode === 'existing' ? (
                                            <Button outline onClick={() => setMode('existing')}>
                                                Existing position
                                            </Button>
                                        ) : (
                                            <Button plain onClick={() => setMode('existing')}>
                                                Existing position
                                            </Button>
                                        )}
                                        {mode === 'new' ? (
                                            <Button outline onClick={() => setMode('new')}>
                                                Create new position
                                            </Button>
                                        ) : (
                                            <Button plain onClick={() => setMode('new')}>
                                                Create new position
                                            </Button>
                                        )}
                                    </div>
                                )}

                                {mode === 'existing' ? (
                                    <Field>
                                        <Label>Unassigned position</Label>
                                        <Select name="position_id" required>
                                            <option value="">Select a position...</option>
                                            {unassigned_positions.map((p) => (
                                                <option key={p.id} value={p.id}>
                                                    {p.identifier}
                                                    {p.display_name ? ` — ${p.display_name}` : ''}
                                                </option>
                                            ))}
                                        </Select>
                                        {errors.position_id && <ErrorMessage>{errors.position_id}</ErrorMessage>}
                                    </Field>
                                ) : (
                                    <>
                                        <input type="hidden" name="position_id" value={0} />
                                        <Field>
                                            <Label>New position identifier</Label>
                                            <Input
                                                name="new_identifier"
                                                placeholder="e.g. 104"
                                                required
                                                invalid={Boolean(errors.new_identifier)}
                                            />
                                            <Description>Created unassigned and bound to this invitation.</Description>
                                            {errors.new_identifier && (
                                                <ErrorMessage>{errors.new_identifier}</ErrorMessage>
                                            )}
                                        </Field>

                                        <Field>
                                            <Label>Position display name (optional)</Label>
                                            <Input
                                                name="new_display_name"
                                                placeholder="e.g. House Atreides"
                                                invalid={Boolean(errors.new_display_name)}
                                            />
                                            {errors.new_display_name && (
                                                <ErrorMessage>{errors.new_display_name}</ErrorMessage>
                                            )}
                                        </Field>
                                    </>
                                )}

                                <Field>
                                    <Label>Expires in (days)</Label>
                                    <Input
                                        type="number"
                                        name="days"
                                        defaultValue={default_days}
                                        min={1}
                                        max={30}
                                        invalid={Boolean(errors.days)}
                                    />
                                    {errors.days && <ErrorMessage>{errors.days}</ErrorMessage>}
                                </Field>

                                <CheckboxField>
                                    <Checkbox name="send_email" value="true" />
                                    <Label>Email the invitation link</Label>
                                </CheckboxField>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex items-center justify-between">
                            <Button plain href={`/gm/${game.id}/players`}>
                                Cancel
                            </Button>
                            <Button type="submit" disabled={processing}>
                                {processing ? 'Creating invitation...' : 'Create invitation'}
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </GmLayout>
    );
}
