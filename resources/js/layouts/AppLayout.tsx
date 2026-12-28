import {
    ArchiveBoxIcon,
    ArrowRightEndOnRectangleIcon,
    ArrowRightStartOnRectangleIcon,
    ChevronUpIcon,
    ClipboardDocumentListIcon,
    Cog6ToothIcon,
    ComputerDesktopIcon,
    EnvelopeIcon,
    GlobeAltIcon,
    KeyIcon,
    LockClosedIcon,
    ShieldCheckIcon,
    Squares2X2Icon,
    UserCircleIcon,
    UsersIcon,
} from '@heroicons/react/16/solid';
import { router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Avatar } from '@/components/catalyst/avatar';
import { Button } from '@/components/catalyst/button';
import {
    Dropdown,
    DropdownButton,
    DropdownDivider,
    DropdownHeader,
    DropdownItem,
    DropdownLabel,
    DropdownMenu,
} from '@/components/catalyst/dropdown';
import { Heading } from '@/components/catalyst/heading';
import { Navbar, NavbarItem, NavbarSection, NavbarSpacer } from '@/components/catalyst/navbar';
import {
    Sidebar,
    SidebarBody,
    SidebarFooter,
    SidebarHeader,
    SidebarHeading,
    SidebarItem,
    SidebarLabel,
    SidebarSection,
    SidebarSpacer,
} from '@/components/catalyst/sidebar';
import { SidebarLayout } from '@/components/catalyst/sidebar-layout';
import type { SharedProps } from '@/types';

type AppLayoutProps = {
    title?: string;
    children: ReactNode;
};

function userInitials(name: string): string {
    const parts = name.trim().split(/\s+/).filter(Boolean);
    if (parts.length === 0) {
        return '?';
    }
    if (parts.length === 1) {
        return parts[0].slice(0, 2).toUpperCase();
    }
    return `${parts[0][0]}${parts[parts.length - 1][0]}`.toUpperCase();
}

export default function AppLayout({ title, children }: AppLayoutProps) {
    const page = usePage<SharedProps>();
    const { name, status, auth } = page.props;
    const flashStatus = page.flash?.status;
    const notice = typeof flashStatus === 'string' && flashStatus.length > 0 ? flashStatus : status;
    const pathname = page.url.split('?')[0];

    const appName = name && name !== 'Laravel' ? name : 'PBeM Exchange';
    const initials = auth.user ? userInitials(auth.user.name) : '';

    return (
        <SidebarLayout
            navbar={
                <Navbar>
                    <NavbarSpacer />
                    <NavbarSection>
                        {auth.user ? (
                            <Dropdown>
                                <DropdownButton as={NavbarItem} aria-label="Account menu">
                                    <Avatar
                                        initials={initials}
                                        square
                                        className="bg-zinc-900 text-white dark:bg-white dark:text-zinc-900"
                                    />
                                </DropdownButton>
                                <DropdownMenu className="min-w-64" anchor="bottom end">
                                    <DropdownHeader>
                                        <div className="pr-6">
                                            <div className="truncate text-sm/6 font-medium text-zinc-900 dark:text-white">
                                                {auth.user.name}
                                            </div>
                                            <div className="truncate text-xs text-zinc-500 dark:text-zinc-400">
                                                {auth.user.email}
                                            </div>
                                        </div>
                                    </DropdownHeader>
                                    <DropdownDivider />
                                    <DropdownItem href="/account">
                                        <UserCircleIcon />
                                        <DropdownLabel>Account settings</DropdownLabel>
                                    </DropdownItem>
                                    <DropdownItem href="/account/tokens">
                                        <KeyIcon />
                                        <DropdownLabel>API tokens</DropdownLabel>
                                    </DropdownItem>
                                    <DropdownDivider />
                                    <DropdownItem onClick={() => router.post('/logout')}>
                                        <ArrowRightStartOnRectangleIcon />
                                        <DropdownLabel>
                                            {auth.impersonator ? 'Stop impersonating' : 'Sign out'}
                                        </DropdownLabel>
                                    </DropdownItem>
                                </DropdownMenu>
                            </Dropdown>
                        ) : (
                            <NavbarItem href="/login">
                                <ArrowRightEndOnRectangleIcon />
                                <span>Sign in</span>
                            </NavbarItem>
                        )}
                    </NavbarSection>
                </Navbar>
            }
            sidebar={
                <Sidebar>
                    <SidebarHeader>
                        <SidebarItem href="/dashboard">
                            <SidebarLabel>{appName}</SidebarLabel>
                        </SidebarItem>
                    </SidebarHeader>

                    <SidebarBody>
                        {auth.user && (
                            <SidebarSection>
                                <SidebarItem href="/dashboard" current={pathname === '/dashboard'}>
                                    <Squares2X2Icon />
                                    <SidebarLabel>My Games</SidebarLabel>
                                </SidebarItem>
                            </SidebarSection>
                        )}

                        {auth.user && (
                            <SidebarSection>
                                <SidebarHeading>Account</SidebarHeading>
                                <SidebarItem href="/account" current={pathname === '/account'}>
                                    <UserCircleIcon />
                                    <SidebarLabel>Profile</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/account/password" current={pathname === '/account/password'}>
                                    <LockClosedIcon />
                                    <SidebarLabel>Password</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/account/sessions" current={pathname === '/account/sessions'}>
                                    <ComputerDesktopIcon />
                                    <SidebarLabel>Sessions</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/account/tokens" current={pathname === '/account/tokens'}>
                                    <KeyIcon />
                                    <SidebarLabel>API Tokens</SidebarLabel>
                                </SidebarItem>
                            </SidebarSection>
                        )}

                        {auth.can.admin && (
                            <SidebarSection>
                                <SidebarHeading>Administration</SidebarHeading>
                                <SidebarItem href="/admin" current={pathname === '/admin'}>
                                    <Squares2X2Icon />
                                    <SidebarLabel>Overview</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/admin/accounts" current={pathname.startsWith('/admin/accounts')}>
                                    <UsersIcon />
                                    <SidebarLabel>Accounts</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/admin/games" current={pathname.startsWith('/admin/games')}>
                                    <GlobeAltIcon />
                                    <SidebarLabel>Games</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/admin/roles" current={pathname.startsWith('/admin/roles')}>
                                    <ShieldCheckIcon />
                                    <SidebarLabel>Roles</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem
                                    href="/admin/invitations"
                                    current={pathname.startsWith('/admin/invitations')}
                                >
                                    <EnvelopeIcon />
                                    <SidebarLabel>Invitations</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/admin/storage" current={pathname.startsWith('/admin/storage')}>
                                    <ArchiveBoxIcon />
                                    <SidebarLabel>Storage</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/admin/audit" current={pathname.startsWith('/admin/audit')}>
                                    <ClipboardDocumentListIcon />
                                    <SidebarLabel>Audit Log</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/admin/settings" current={pathname.startsWith('/admin/settings')}>
                                    <Cog6ToothIcon />
                                    <SidebarLabel>Settings</SidebarLabel>
                                </SidebarItem>
                            </SidebarSection>
                        )}

                        <SidebarSpacer />
                    </SidebarBody>

                    <SidebarFooter className="max-lg:hidden">
                        {auth.user ? (
                            <Dropdown>
                                <DropdownButton as={SidebarItem}>
                                    <span className="flex min-w-0 items-center gap-3">
                                        <Avatar
                                            initials={initials}
                                            square
                                            className="size-10 bg-zinc-900 text-white dark:bg-white dark:text-zinc-900"
                                        />
                                        <span className="min-w-0">
                                            <span className="block truncate text-sm/5 font-medium text-zinc-950 dark:text-white">
                                                {auth.user.name}
                                            </span>
                                            <span className="block truncate text-xs/5 font-normal text-zinc-500 dark:text-zinc-400">
                                                {auth.user.is_admin ? 'Administrator' : 'Member'}
                                            </span>
                                        </span>
                                    </span>
                                    <ChevronUpIcon />
                                </DropdownButton>
                                <DropdownMenu className="min-w-64" anchor="top start">
                                    <DropdownHeader>
                                        <div className="pr-6">
                                            <div className="text-xs text-zinc-500 dark:text-zinc-400">Signed in as</div>
                                            <div className="truncate text-sm/6 font-medium text-zinc-900 dark:text-white">
                                                {auth.user.email}
                                            </div>
                                        </div>
                                    </DropdownHeader>
                                    <DropdownDivider />
                                    <DropdownItem onClick={() => router.post('/logout')}>
                                        <ArrowRightStartOnRectangleIcon />
                                        <DropdownLabel>
                                            {auth.impersonator ? 'Stop impersonating' : 'Sign out'}
                                        </DropdownLabel>
                                    </DropdownItem>
                                </DropdownMenu>
                            </Dropdown>
                        ) : (
                            <SidebarItem href="/login" current={pathname === '/login'}>
                                <ArrowRightEndOnRectangleIcon />
                                <SidebarLabel>Sign in</SidebarLabel>
                            </SidebarItem>
                        )}
                    </SidebarFooter>
                </Sidebar>
            }
        >
            {auth.impersonator && auth.user && (
                <div className="mb-6 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-950 dark:border-amber-500/40 dark:bg-amber-500/10 dark:text-amber-200">
                    <div>
                        Impersonating <strong>{auth.user.name}</strong> ({auth.user.email}) — signed in as{' '}
                        <strong>{auth.impersonator.name}</strong>.
                    </div>
                    <Button outline onClick={() => router.delete('/impersonation')}>
                        Stop impersonating
                    </Button>
                </div>
            )}

            {typeof notice === 'string' && notice.length > 0 && (
                <div className="mb-6 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-200">
                    {notice}
                </div>
            )}

            {title && <Heading className="mb-6">{title}</Heading>}

            {children}
        </SidebarLayout>
    );
}
