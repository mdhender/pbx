import { Form, Head, router } from '@inertiajs/react';
import { useState } from 'react';
import { Alert, AlertActions, AlertDescription, AlertTitle } from '@/components/catalyst/alert';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { User } from '@/types';

type EditProps = {
    account: User;
    can: {
        suspend: boolean;
        impersonate: boolean;
    };
};

export default function Edit({ account, can }: EditProps) {
    const [resetOpen, setResetOpen] = useState(false);

    return (
        <AppLayout title={`Edit Account: ${account.name}`}>
            <Head title={`Edit ${account.name}`} />
            <Form action={`/admin/accounts/${account.id}`} method="patch" className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>Account details</Subheading>
                                <Text className="mt-1">Update display name, email address, or suspension status.</Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Display name</Label>
                                    <Input
                                        name="name"
                                        defaultValue={account.name}
                                        required
                                        invalid={Boolean(errors.name)}
                                    />
                                    {errors.name && <ErrorMessage>{errors.name}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Email address</Label>
                                    <Input
                                        type="email"
                                        name="email"
                                        defaultValue={account.email}
                                        required
                                        invalid={Boolean(errors.email)}
                                    />
                                    {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Status</Label>
                                    <Select
                                        name="status"
                                        defaultValue={account.suspended_at ? 'suspended' : 'active'}
                                        disabled={!account.suspended_at && !can.suspend}
                                    >
                                        <option value="active">Active</option>
                                        <option value="suspended">Suspended</option>
                                    </Select>
                                    {!account.suspended_at && !can.suspend && (
                                        <Description>
                                            You cannot suspend your own account or the last active administrator.
                                        </Description>
                                    )}
                                    {errors.status && <ErrorMessage>{errors.status}</ErrorMessage>}
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <div className="flex items-center justify-between gap-4">
                            <Button plain href="/admin/accounts">
                                Back to accounts
                            </Button>
                            <div className="flex gap-3">
                                {can.impersonate && (
                                    <Button
                                        outline
                                        onClick={() => router.post(`/admin/accounts/${account.id}/impersonate`)}
                                    >
                                        Impersonate
                                    </Button>
                                )}
                                {!account.suspended_at && (
                                    <Button outline onClick={() => setResetOpen(true)}>
                                        Send password reset
                                    </Button>
                                )}
                                <Button type="submit" disabled={processing}>
                                    {processing ? 'Saving...' : 'Save changes'}
                                </Button>
                            </div>
                        </div>
                    </>
                )}
            </Form>

            <Alert open={resetOpen} onClose={setResetOpen}>
                <AlertTitle>Send password reset email?</AlertTitle>
                <AlertDescription>
                    A one-time password reset link will be emailed to <strong>{account.email}</strong>. Their current
                    password stays valid until they use the link.
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setResetOpen(false)}>
                        Cancel
                    </Button>
                    <Button
                        onClick={() => {
                            router.post(
                                `/admin/accounts/${account.id}/password-reset`,
                                {},
                                {
                                    onFinish: () => setResetOpen(false),
                                },
                            );
                        }}
                    >
                        Send reset link
                    </Button>
                </AlertActions>
            </Alert>
        </AppLayout>
    );
}
