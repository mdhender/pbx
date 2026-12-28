import { Form, Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert, AlertActions, AlertDescription, AlertTitle } from '@/components/catalyst/alert';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Code, Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Game, PersonalAccessToken, SharedProps } from '@/types';

type TokensProps = {
    tokens: PersonalAccessToken[];
    managed_games: Game[];
};

export default function Tokens({ tokens, managed_games }: TokensProps) {
    const page = usePage<SharedProps>();
    const plainTextToken = page.flash?.plain_text_token;
    const [revoking, setRevoking] = useState<PersonalAccessToken | null>(null);

    return (
        <AppLayout title="API Tokens">
            <Head title="API tokens" />
            <Text>
                Personal access tokens authenticate automated turn scripts and API clients using Bearer authentication.
            </Text>

            {typeof plainTextToken === 'string' && plainTextToken.length > 0 && (
                <div className="mt-6 rounded-lg border border-amber-300 bg-amber-50 p-4 dark:border-amber-500/30 dark:bg-amber-500/10">
                    <Subheading className="text-amber-950 dark:text-amber-200">Copy your new API token now</Subheading>
                    <Text className="mt-1 text-amber-900 dark:text-amber-200/80">
                        For your security, this token will not be shown again.
                    </Text>
                    <div className="mt-3 overflow-x-auto rounded-md bg-white px-3 py-2 font-mono text-sm text-zinc-900 ring-1 ring-zinc-950/10 dark:bg-zinc-900 dark:text-zinc-100 dark:ring-white/10">
                        {plainTextToken}
                    </div>
                </div>
            )}

            <Form action="/account/tokens" method="post" resetOnSuccess className="mt-8 max-w-2xl">
                {({ errors, processing }) => (
                    <section className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
                        <div>
                            <Subheading>Create a token</Subheading>
                            <Text className="mt-1">Optionally restrict a token to a single game you gamemaster.</Text>
                        </div>
                        <div className="space-y-6">
                            <Field>
                                <Label>Token name</Label>
                                <Input
                                    name="name"
                                    placeholder="e.g. Olympia turn runner"
                                    required
                                    invalid={Boolean(errors.name)}
                                />
                                {errors.name && <ErrorMessage>{errors.name}</ErrorMessage>}
                            </Field>

                            <Field>
                                <Label>Game scope</Label>
                                <Select name="game_id" defaultValue={0}>
                                    <option value={0}>All managed games (game:*)</option>
                                    {managed_games.map((g) => (
                                        <option key={g.id} value={g.id}>
                                            {g.name} (game:{g.id})
                                        </option>
                                    ))}
                                </Select>
                                {errors.game_id && <ErrorMessage>{errors.game_id}</ErrorMessage>}
                            </Field>

                            <Field>
                                <Label>Expiration (days)</Label>
                                <Input
                                    type="number"
                                    name="expires_in_days"
                                    defaultValue={0}
                                    min={0}
                                    max={365}
                                    invalid={Boolean(errors.expires_in_days)}
                                />
                                <Description>Use 0 for no expiration (up to 365 days).</Description>
                                {errors.expires_in_days && <ErrorMessage>{errors.expires_in_days}</ErrorMessage>}
                            </Field>

                            <div className="flex justify-end">
                                <Button type="submit" disabled={processing}>
                                    {processing ? 'Creating...' : 'Create token'}
                                </Button>
                            </div>
                        </div>
                    </section>
                )}
            </Form>

            <Divider className="my-10" soft />

            <Subheading>Your tokens</Subheading>
            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Name</TableHeader>
                        <TableHeader>Scopes</TableHeader>
                        <TableHeader>Last Used</TableHeader>
                        <TableHeader>Expires</TableHeader>
                        <TableHeader className="text-right">Action</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {tokens.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={5} className="text-zinc-500">
                                You have not created any API tokens yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        tokens.map((token) => (
                            <TableRow key={token.id}>
                                <TableCell className="font-medium">{token.name}</TableCell>
                                <TableCell>
                                    <div className="flex flex-wrap gap-1">
                                        {token.scopes.map((scope) => (
                                            <Badge key={scope} color="zinc">
                                                <Code>{scope}</Code>
                                            </Badge>
                                        ))}
                                    </div>
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {token.last_used_at ? new Date(token.last_used_at).toLocaleString() : 'Never'}
                                </TableCell>
                                <TableCell className="text-zinc-500">
                                    {token.expires_at ? new Date(token.expires_at).toLocaleDateString() : 'Never'}
                                </TableCell>
                                <TableCell className="text-right">
                                    <Button plain onClick={() => setRevoking(token)}>
                                        Revoke
                                    </Button>
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>

            <Alert open={revoking !== null} onClose={() => setRevoking(null)}>
                <AlertTitle>Revoke API token?</AlertTitle>
                <AlertDescription>
                    Any scripts or clients using <strong>{revoking?.name}</strong> will immediately lose access.
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setRevoking(null)}>
                        Cancel
                    </Button>
                    <Button
                        color="red"
                        onClick={() => {
                            if (!revoking) return;
                            router.delete(`/account/tokens/${revoking.id}`, {
                                onFinish: () => setRevoking(null),
                            });
                        }}
                    >
                        Revoke token
                    </Button>
                </AlertActions>
            </Alert>
        </AppLayout>
    );
}
