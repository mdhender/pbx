import { Form, Head } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';

export default function Password() {
    return (
        <AppLayout title="Password">
            <Head title="Change password" />
            <Form action="/account/password" method="put" resetOnSuccess className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>Update password</Subheading>
                                <Text className="mt-1">Use a strong password of at least 8 characters.</Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Current password</Label>
                                    <Input
                                        type="password"
                                        name="current_password"
                                        required
                                        autoComplete="current-password"
                                        invalid={Boolean(errors.current_password)}
                                    />
                                    {errors.current_password && <ErrorMessage>{errors.current_password}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>New password</Label>
                                    <Input
                                        type="password"
                                        name="password"
                                        required
                                        autoComplete="new-password"
                                        invalid={Boolean(errors.password)}
                                    />
                                    {errors.password && <ErrorMessage>{errors.password}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Confirm new password</Label>
                                    <Input
                                        type="password"
                                        name="password_confirmation"
                                        required
                                        autoComplete="new-password"
                                    />
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex justify-end">
                            <Button type="submit" disabled={processing}>
                                {processing ? 'Updating...' : 'Update password'}
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
