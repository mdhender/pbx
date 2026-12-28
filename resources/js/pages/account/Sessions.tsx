import { Form, Head, router } from '@inertiajs/react';
import { useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Dialog, DialogActions, DialogBody, DialogDescription, DialogTitle } from '@/components/catalyst/dialog';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Input } from '@/components/catalyst/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { SessionItem } from '@/types';

type SessionsProps = {
    sessions: SessionItem[];
};

export default function Sessions({ sessions }: SessionsProps) {
    const [logoutOthersOpen, setLogoutOthersOpen] = useState(false);

    return (
        <AppLayout title="Active Sessions">
            <Head title="Active sessions" />
            <div className="flex flex-wrap items-end justify-between gap-4">
                <Text>Manage your active browser sessions across devices.</Text>
                <Button outline onClick={() => setLogoutOthersOpen(true)}>
                    Sign out other devices
                </Button>
            </div>

            <Table className="mt-8">
                <TableHead>
                    <TableRow>
                        <TableHeader>Device / Browser</TableHeader>
                        <TableHeader>IP Address</TableHeader>
                        <TableHeader>Last Activity</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {sessions.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={4} className="text-zinc-500">
                                No active database sessions recorded.
                            </TableCell>
                        </TableRow>
                    ) : (
                        sessions.map((session) => (
                            <TableRow key={session.id}>
                                <TableCell className="max-w-md truncate font-medium">
                                    {session.user_agent || 'Unknown browser'}
                                    {session.current && (
                                        <Badge color="emerald" className="ml-2">
                                            Current
                                        </Badge>
                                    )}
                                </TableCell>
                                <TableCell className="text-zinc-500">{session.ip_address || '—'}</TableCell>
                                <TableCell className="text-zinc-500">
                                    {new Date(session.last_activity).toLocaleString()}
                                </TableCell>
                                <TableCell className="text-right">
                                    {!session.current && (
                                        <Button plain onClick={() => router.delete(`/account/sessions/${session.id}`)}>
                                            Sign out
                                        </Button>
                                    )}
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>

            <Dialog open={logoutOthersOpen} onClose={setLogoutOthersOpen}>
                <DialogTitle>Sign out other browser sessions</DialogTitle>
                <DialogDescription>
                    Enter your current password to confirm you want to sign out of your other devices.
                </DialogDescription>
                <Form action="/account/sessions" method="delete" onSuccess={() => setLogoutOthersOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            <DialogBody>
                                <Field>
                                    <Label>Password</Label>
                                    <Input
                                        type="password"
                                        name="password"
                                        required
                                        autoComplete="current-password"
                                        invalid={Boolean(errors.password)}
                                    />
                                    {errors.password && <ErrorMessage>{errors.password}</ErrorMessage>}
                                </Field>
                            </DialogBody>
                            <DialogActions>
                                <Button plain onClick={() => setLogoutOthersOpen(false)}>
                                    Cancel
                                </Button>
                                <Button type="submit" color="red" disabled={processing}>
                                    {processing ? 'Signing out...' : 'Sign out other devices'}
                                </Button>
                            </DialogActions>
                        </>
                    )}
                </Form>
            </Dialog>
        </AppLayout>
    );
}
