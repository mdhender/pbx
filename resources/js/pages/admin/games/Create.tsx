import { Form, Head } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout title="Create Game">
            <Head title="Admin · Create Game" />
            <Form action="/admin/games" method="post" className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>Game identity</Subheading>
                                <Text className="mt-1">
                                    The slug is used in export archive filenames and API routes.
                                </Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Game name</Label>
                                    <Input
                                        name="name"
                                        placeholder="e.g. Olympia G4"
                                        required
                                        invalid={Boolean(errors.name)}
                                    />
                                    {errors.name && <ErrorMessage>{errors.name}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Slug</Label>
                                    <Input
                                        name="slug"
                                        placeholder="e.g. olympia-g4"
                                        required
                                        invalid={Boolean(errors.slug)}
                                    />
                                    <Description>Lowercase letters, digits, and hyphens only.</Description>
                                    {errors.slug && <ErrorMessage>{errors.slug}</ErrorMessage>}
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex items-center justify-between">
                            <Button plain href="/admin/games">
                                Cancel
                            </Button>
                            <Button type="submit" disabled={processing}>
                                {processing ? 'Creating...' : 'Create game'}
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
