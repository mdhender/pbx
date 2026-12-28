import { Form, Head } from '@inertiajs/react';
import { AuthLayout } from '@/components/catalyst/auth-layout';
import { Button } from '@/components/catalyst/button';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Heading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';

type ResetPasswordProps = {
    token: string;
    email: string;
};

export default function ResetPassword({ token, email }: ResetPasswordProps) {
    return (
        <AuthLayout>
            <Head title="Choose a new password" />
            <Form action="/reset-password" method="post" className="grid w-full max-w-sm grid-cols-1 gap-6">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <Heading>Choose a new password</Heading>
                            <Text className="mt-1">Enter a new password for your account.</Text>
                        </div>

                        <input type="hidden" name="token" value={token} />

                        <Field>
                            <Label>Email</Label>
                            <Input
                                type="email"
                                name="email"
                                defaultValue={email}
                                required
                                autoComplete="email"
                                invalid={Boolean(errors.email)}
                            />
                            {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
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
                            <Label>Confirm password</Label>
                            <Input type="password" name="password_confirmation" required autoComplete="new-password" />
                        </Field>

                        <Button type="submit" disabled={processing} className="w-full">
                            {processing ? 'Updating password...' : 'Reset password'}
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
