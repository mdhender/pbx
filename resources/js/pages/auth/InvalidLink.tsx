import { Head } from '@inertiajs/react';
import { AuthLayout } from '@/components/catalyst/auth-layout';
import { Button } from '@/components/catalyst/button';
import { Heading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';

export default function InvalidLink() {
    return (
        <AuthLayout>
            <Head title="Link unavailable" />
            <div className="grid w-full max-w-sm grid-cols-1 gap-6">
                <div>
                    <Heading>Link unavailable</Heading>
                    <Text className="mt-2">
                        This invitation or reset link is invalid, has expired, or has already been used.
                    </Text>
                </div>
                <Button href="/login" className="w-full">
                    Go to sign in
                </Button>
            </div>
        </AuthLayout>
    );
}
