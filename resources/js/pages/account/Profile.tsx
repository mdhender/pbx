import { Form, Head, usePage } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

export default function Profile() {
    const { auth } = usePage<SharedProps>().props;
    const user = auth.user;

    return (
        <AppLayout title="Profile">
            <Head title="Profile" />
            <Form action="/account" method="patch" className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>Account identity</Subheading>
                                <Text className="mt-1">
                                    Your display name is shown to gamemasters and administrators.
                                </Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Display name</Label>
                                    <Input
                                        name="name"
                                        defaultValue={user?.name ?? ''}
                                        required
                                        invalid={Boolean(errors.name)}
                                    />
                                    {errors.name && <ErrorMessage>{errors.name}</ErrorMessage>}
                                </Field>

                                <Field disabled>
                                    <Label>Email address</Label>
                                    <Input type="email" value={user?.email ?? ''} readOnly />
                                    <Description>
                                        Contact a site administrator to change your email address.
                                    </Description>
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex justify-end">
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
