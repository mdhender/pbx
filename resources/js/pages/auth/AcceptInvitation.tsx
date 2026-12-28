import { Form, Head, usePage } from '@inertiajs/react';
import { AuthLayout } from '@/components/catalyst/auth-layout';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Heading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Strong, Text } from '@/components/catalyst/text';
import type { SharedProps } from '@/types';

type AcceptInvitationProps = {
    token: string;
    email: string;
    scope: string;
    expires_at: string;
    account_exists: boolean;
};

export default function AcceptInvitation({ token, email, scope, account_exists }: AcceptInvitationProps) {
    const { auth } = usePage<SharedProps>().props;
    const signedIn = auth.user !== null;

    return (
        <AuthLayout>
            <Head title="Accept invitation" />
            <Form action="/invitations/accept" method="post" className="grid w-full max-w-sm grid-cols-1 gap-6">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <Badge color="blue">{scope}</Badge>
                            <Heading className="mt-3">Accept invitation</Heading>
                            <Text className="mt-1">
                                Invited address: <Strong>{email}</Strong>
                            </Text>
                        </div>

                        <input type="hidden" name="token" value={token} />

                        {signedIn ? (
                            <Text>
                                Accepting as <Strong>{auth.user?.name}</Strong> ({auth.user?.email}).
                            </Text>
                        ) : account_exists ? (
                            <Field>
                                <Label>Account password</Label>
                                <Input
                                    type="password"
                                    name="password"
                                    required
                                    autoComplete="current-password"
                                    invalid={Boolean(errors.password)}
                                />
                                {errors.password && <ErrorMessage>{errors.password}</ErrorMessage>}
                            </Field>
                        ) : (
                            <>
                                <Field>
                                    <Label>Display name</Label>
                                    <Input
                                        type="text"
                                        name="name"
                                        required
                                        autoComplete="name"
                                        invalid={Boolean(errors.name)}
                                    />
                                    {errors.name && <ErrorMessage>{errors.name}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Password</Label>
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
                                    <Label>Confirm password</Label>
                                    <Input
                                        type="password"
                                        name="password_confirmation"
                                        required
                                        autoComplete="new-password"
                                    />
                                </Field>
                            </>
                        )}

                        <Button type="submit" disabled={processing} className="w-full">
                            {processing
                                ? 'Accepting...'
                                : signedIn
                                  ? 'Accept invitation'
                                  : account_exists
                                    ? 'Sign in and accept'
                                    : 'Create account and accept'}
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
