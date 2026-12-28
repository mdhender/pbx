import { Form, Head } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';

type SettingsProps = {
    settings: {
        site_name: string;
        invitation_lifetime_days: number;
        reset_lifetime_minutes: number;
        max_upload_mb: number;
        default_game_quota_mb: number;
        deleted_file_retention_days: number;
    };
};

export default function Settings({ settings }: SettingsProps) {
    return (
        <AppLayout title="Site Settings">
            <Head title="Admin · Settings" />
            <Form action="/admin/settings" method="patch" className="max-w-2xl">
                {({ errors, processing }) => (
                    <>
                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>General</Subheading>
                                <Text className="mt-1">Site branding and default link expiration windows.</Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Site name</Label>
                                    <Input
                                        name="site_name"
                                        defaultValue={settings.site_name}
                                        required
                                        invalid={Boolean(errors.site_name)}
                                    />
                                    {errors.site_name && <ErrorMessage>{errors.site_name}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Default invitation lifetime (days)</Label>
                                    <Input
                                        type="number"
                                        name="invitation_lifetime_days"
                                        defaultValue={settings.invitation_lifetime_days}
                                        min={1}
                                        max={30}
                                        required
                                        invalid={Boolean(errors.invitation_lifetime_days)}
                                    />
                                    {errors.invitation_lifetime_days && (
                                        <ErrorMessage>{errors.invitation_lifetime_days}</ErrorMessage>
                                    )}
                                </Field>

                                <Field>
                                    <Label>Password reset lifetime (minutes)</Label>
                                    <Input
                                        type="number"
                                        name="reset_lifetime_minutes"
                                        defaultValue={settings.reset_lifetime_minutes}
                                        min={5}
                                        max={1440}
                                        required
                                        invalid={Boolean(errors.reset_lifetime_minutes)}
                                    />
                                    {errors.reset_lifetime_minutes && (
                                        <ErrorMessage>{errors.reset_lifetime_minutes}</ErrorMessage>
                                    )}
                                </Field>
                            </div>
                        </section>

                        <Divider className="my-8" soft />

                        <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            <div>
                                <Subheading>Storage & retention</Subheading>
                                <Text className="mt-1">
                                    Upload limits, default game quotas, and soft-delete purge policy.
                                </Text>
                            </div>
                            <div className="space-y-6">
                                <Field>
                                    <Label>Max single-file upload (MB)</Label>
                                    <Input
                                        type="number"
                                        name="max_upload_mb"
                                        defaultValue={settings.max_upload_mb}
                                        min={1}
                                        max={500}
                                        required
                                        invalid={Boolean(errors.max_upload_mb)}
                                    />
                                    {errors.max_upload_mb && <ErrorMessage>{errors.max_upload_mb}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Default game quota (MB)</Label>
                                    <Input
                                        type="number"
                                        name="default_game_quota_mb"
                                        defaultValue={settings.default_game_quota_mb}
                                        min={1}
                                        max={1048576}
                                        required
                                        invalid={Boolean(errors.default_game_quota_mb)}
                                    />
                                    {errors.default_game_quota_mb && (
                                        <ErrorMessage>{errors.default_game_quota_mb}</ErrorMessage>
                                    )}
                                </Field>

                                <Field>
                                    <Label>Deleted-file retention (days)</Label>
                                    <Input
                                        type="number"
                                        name="deleted_file_retention_days"
                                        defaultValue={settings.deleted_file_retention_days}
                                        min={0}
                                        max={3650}
                                        required
                                        invalid={Boolean(errors.deleted_file_retention_days)}
                                    />
                                    <Description>
                                        Set to 0 to allow immediate purging of soft-deleted files.
                                    </Description>
                                    {errors.deleted_file_retention_days && (
                                        <ErrorMessage>{errors.deleted_file_retention_days}</ErrorMessage>
                                    )}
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
        </AppLayout>
    );
}
