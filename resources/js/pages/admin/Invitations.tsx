import { Form, Head, router, usePage } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { Divider } from '@/components/catalyst/divider';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { InvitationRow, SharedProps } from '@/types';

type InvitationsProps = {
    invitations: InvitationRow[];
    default_days: number;
};

export default function Invitations({ invitations, default_days }: InvitationsProps) {
    const page = usePage<SharedProps>();
    const acceptUrl = page.flash?.accept_url;

    return (
        <AppLayout title="Invitations">
            <Head title="Admin · Invitations" />
            <Text>Invite new users or grant site administrator access via single-use links.</Text>

            {typeof acceptUrl === 'string' && acceptUrl.length > 0 && (
                <div className="mt-6 rounded-lg border border-amber-300 bg-amber-50 p-4 dark:border-amber-500/30 dark:bg-amber-500/10">
                    <Subheading className="text-amber-950 dark:text-amber-200">One-time invitation link</Subheading>
                    <Text className="mt-1 text-amber-900 dark:text-amber-200/80">
                        Share this link with the invitee. It will not be displayed again.
                    </Text>
                    <div className="mt-3 overflow-x-auto rounded-md bg-white px-3 py-2 font-mono text-sm text-zinc-900 ring-1 ring-zinc-950/10 dark:bg-zinc-900 dark:text-zinc-100 dark:ring-white/10">
                        {acceptUrl}
                    </div>
                </div>
            )}

            <Form action="/admin/invitations" method="post" resetOnSuccess className="mt-8 max-w-2xl">
                {({ errors, processing }) => (
                    <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                        <div>
                            <Subheading>Create invitation</Subheading>
                            <Text className="mt-1">Invitations expire automatically after the configured window.</Text>
                        </div>
                        <div className="space-y-5">
                            <Field>
                                <Label>Email address</Label>
                                <Input
                                    type="email"
                                    name="email"
                                    required
                                    placeholder="player@example.com"
                                    invalid={Boolean(errors.email)}
                                />
                                {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
                            </Field>

                            <Field>
                                <Label>Site role</Label>
                                <Select name="site_role" defaultValue="">
                                    <option value="">Standard member</option>
                                    <option value="administrator">Site administrator</option>
                                </Select>
                            </Field>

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

                            <div className="flex justify-end">
                                <Button type="submit" disabled={processing}>
                                    {processing ? 'Creating...' : 'Create invitation'}
                                </Button>
                            </div>
                        </div>
                    </section>
                )}
            </Form>

            <Divider className="my-10" soft />

            <Subheading>Recent invitations</Subheading>
            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Email</TableHeader>
                        <TableHeader>Scope</TableHeader>
                        <TableHeader>Status</TableHeader>
                        <TableHeader>Expires</TableHeader>
                        <TableHeader className="text-right">Actions</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {invitations.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={5} className="text-zinc-500">
                                No invitations yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        invitations.map((inv) => (
                            <TableRow key={inv.id}>
                                <TableCell className="font-medium">{inv.email}</TableCell>
                                <TableCell className="text-zinc-500">{inv.scope}</TableCell>
                                <TableCell>
                                    <Badge
                                        color={
                                            inv.status === 'Pending'
                                                ? 'blue'
                                                : inv.status === 'Accepted'
                                                  ? 'emerald'
                                                  : 'zinc'
                                        }
                                    >
                                        {inv.status}
                                    </Badge>
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {new Date(inv.expires_at).toLocaleDateString()}
                                </TableCell>
                                <TableCell className="text-right">
                                    <div className="flex justify-end gap-2">
                                        {inv.status !== 'Accepted' && (
                                            <Button
                                                plain
                                                onClick={() => router.post(`/admin/invitations/${inv.id}/reissue`)}
                                            >
                                                Reissue
                                            </Button>
                                        )}
                                        {inv.pending && (
                                            <Button plain onClick={() => router.delete(`/admin/invitations/${inv.id}`)}>
                                                Revoke
                                            </Button>
                                        )}
                                    </div>
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>
        </AppLayout>
    );
}
