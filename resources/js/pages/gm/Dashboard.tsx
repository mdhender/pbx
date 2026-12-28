import { Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Subheading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';
import GmLayout from '@/layouts/GmLayout';
import type { GameInstance, Turn } from '@/types';

type DashboardProps = {
    game: GameInstance;
    current_turn: Turn | null;
    stats: {
        total_turns: number;
        active_positions: number;
        assigned_positions: number;
    };
};

function turnStateColor(state: Turn['state']) {
    switch (state) {
        case 'open':
            return 'emerald' as const;
        case 'locked':
            return 'amber' as const;
        case 'published':
            return 'blue' as const;
        case 'draft':
            return 'zinc' as const;
        default:
            return 'zinc' as const;
    }
}

export default function Dashboard({ game, current_turn, stats }: DashboardProps) {
    return (
        <GmLayout game={game}>
            <Head title={`${game.name} · Gamemaster`} />

            <div className="grid gap-6 sm:grid-cols-3">
                <div className="rounded-xl border border-zinc-950/10 p-5 dark:border-white/10">
                    <Text>Current turn</Text>
                    <div className="mt-2 flex items-center gap-2">
                        <span className="text-2xl font-semibold text-zinc-950 dark:text-white">
                            {current_turn ? `Turn ${current_turn.label}` : 'None'}
                        </span>
                        {current_turn && <Badge color={turnStateColor(current_turn.state)}>{current_turn.state}</Badge>}
                    </div>
                    {current_turn && (
                        <div className="mt-3">
                            <Button outline href={`/gm/${game.id}/turns/${current_turn.id}`}>
                                Manage turn
                            </Button>
                        </div>
                    )}
                </div>

                <div className="rounded-xl border border-zinc-950/10 p-5 dark:border-white/10">
                    <Text>Assigned positions</Text>
                    <div className="mt-2 text-2xl font-semibold text-zinc-950 dark:text-white">
                        {stats.assigned_positions} / {stats.active_positions}
                    </div>
                    <div className="mt-3">
                        <Button plain href={`/gm/${game.id}/players`}>
                            Manage players
                        </Button>
                    </div>
                </div>

                <div className="rounded-xl border border-zinc-950/10 p-5 dark:border-white/10">
                    <Text>Total turns</Text>
                    <div className="mt-2 text-2xl font-semibold text-zinc-950 dark:text-white">{stats.total_turns}</div>
                    <div className="mt-3">
                        <Button plain href={`/gm/${game.id}/turns`}>
                            All turns
                        </Button>
                    </div>
                </div>
            </div>

            {!current_turn && game.status === 'active' && (
                <>
                    <Divider className="my-8" soft />
                    <div className="rounded-xl border border-dashed border-zinc-950/15 p-8 text-center dark:border-white/15">
                        <Subheading>Ready to start?</Subheading>
                        <Text className="mt-2">Create your first draft turn and open it when players are ready.</Text>
                        <div className="mt-4">
                            <Button href={`/gm/${game.id}/turns/create`}>Create first turn</Button>
                        </div>
                    </div>
                </>
            )}
        </GmLayout>
    );
}
