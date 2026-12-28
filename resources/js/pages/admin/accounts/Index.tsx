import { Head, router } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import AppLayout from '@/layouts/AppLayout';
import type { User } from '@/types';

type IndexProps = {
    users: User[];
    filters: {
        q?: string;
        status?: string;
    };
};

export default function Index({ users, filters }: IndexProps) {
    function updateFilter(next: { q?: string; status?: string }) {
        router.get('/admin/accounts', { ...filters, ...next }, { preserveState: true, replace: true });
    }

    return (
        <AppLayout title="Accounts">
            <Head title="Admin · Accounts" />
            <div className="flex flex-wrap items-center gap-4">
                <div className="w-full max-w-xs">
                    <Input
                        type="search"
                        placeholder="Search by name or email..."
                        defaultValue={filters.q ?? ''}
                        onChange={(e) => updateFilter({ q: e.target.value })}
                    />
                </div>
                <div className="w-44">
                    <Select
                        value={filters.status ?? ''}
                        onChange={(e) => updateFilter({ status: e.target.value })}
                        aria-label="Filter by status"
                    >
                        <option value="">All statuses</option>
                        <option value="active">Active</option>
                        <option value="suspended">Suspended</option>
                    </Select>
                </div>
            </div>

            <Table className="mt-6">
                <TableHead>
                    <TableRow>
                        <TableHeader>Name</TableHeader>
                        <TableHeader>Email</TableHeader>
                        <TableHeader>Role</TableHeader>
                        <TableHeader>Status</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {users.map((user) => (
                        <TableRow key={user.id}>
                            <TableCell className="font-medium">{user.name}</TableCell>
                            <TableCell className="text-zinc-500">{user.email}</TableCell>
                            <TableCell>
                                {user.is_admin ? (
                                    <Badge color="purple">Administrator</Badge>
                                ) : (
                                    <Badge color="zinc">Member</Badge>
                                )}
                            </TableCell>
                            <TableCell>
                                {user.suspended_at ? (
                                    <Badge color="red">Suspended</Badge>
                                ) : (
                                    <Badge color="emerald">Active</Badge>
                                )}
                            </TableCell>
                            <TableCell className="text-right">
                                <div className="flex justify-end gap-2">
                                    {!user.is_admin && !user.suspended_at && (
                                        <Button
                                            plain
                                            onClick={() => router.post(`/admin/accounts/${user.id}/impersonate`)}
                                        >
                                            Impersonate
                                        </Button>
                                    )}
                                    <Button plain href={`/admin/accounts/${user.id}/edit`}>
                                        Edit
                                    </Button>
                                </div>
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AppLayout>
    );
}
