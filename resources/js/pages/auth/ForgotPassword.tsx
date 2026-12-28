import { Form, Head, usePage } from '@inertiajs/react';
import { AuthLayout } from '@/components/catalyst/auth-layout';
import { Button } from '@/components/catalyst/button';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Heading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text, TextLink } from '@/components/catalyst/text';
import type { SharedProps } from '@/types';

export default function ForgotPassword() {
    const page = usePage<SharedProps>();
    const flashStatus = page.flash?.status;

    return (
        <AuthLayout>
            <Head title="Reset password" />
            <Form action="/forgot-password" method="post" className="grid w-full max-w-sm grid-cols-1 gap-8">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <Heading>Reset your password</Heading>
                            <Text className="mt-1">
                                Enter your email address and we will send you a password reset link.
                            </Text>
                        </div>

                        {typeof flashStatus === 'string' && flashStatus.length > 0 && (
                            <div className="rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-200">
                                {flashStatus}
                            </div>
                        )}

                        <Field>
                            <Label>Email</Label>
                            <Input
                                type="email"
                                name="email"
                                required
                                autoComplete="email"
                                invalid={Boolean(errors.email)}
                            />
                            {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
                        </Field>

                        <Button type="submit" disabled={processing} className="w-full">
                            {processing ? 'Sending link...' : 'Send reset link'}
                        </Button>

                        <Text className="text-center">
                            Remembered it? <TextLink href="/login">Back to sign in</TextLink>
                        </Text>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
