<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { shortDate } from '@/lib/dates';
import { goalNote } from '@/lib/goals';
import { compareMoney, formatMoney } from '@/lib/money';
import type { Goal, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    goal: Goal;
    shares: { name: string; fund: boolean; saved: string }[];
    entries: {
        id: string;
        kind: 'reserve' | 'release' | 'spend' | 'refund' | 'move_in';
        amount: string;
        occurred_on: string;
        author: string;
        account: string;
    }[];
    mine: string;
    fund: string;
    personalId: string;
    canManage: boolean;
    today: string;
}>();

const url = computed(() => `/w/${props.workspace.id}/goals/${props.goal.id}`);
const isFamily = computed(() => props.workspace.kind === 'family');
const positive = (amount: string) => compareMoney(amount, '0.00') > 0;
const total = computed(() => formatMoney(props.goal.saved).split('.'));
const canRelease = computed(() => positive(props.mine) || (props.canManage && positive(props.fund)));
const labels = {
    reserve: 'Apartado',
    release: 'Sacado',
    spend: 'Usado en un gasto',
    refund: 'Devuelto',
    move_in: 'Movido a otra cuenta',
};
const signs = { reserve: '+', release: '−', spend: '−', refund: '+', move_in: '' };
const entryNote = (e: (typeof props.entries)[number]) =>
    [shortDate(e.occurred_on, props.today), isFamily.value && e.author, e.account].filter(Boolean).join(' · ');
</script>

<template>
    <AppLayout :title="goal.name" :workspace="workspace" section="home" :back="`/w/${workspace.id}/goals`">
        <template #hero>
            <div class="mt-4">
                <p class="font-semibold">{{ isFamily ? 'Llevan' : 'Llevas' }}</p>
                <p
                    class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,8vw,92px)]"
                >
                    {{ total[0] }}<small class="text-[0.5em] tracking-normal">.{{ total[1] }}</small>
                </p>
                <p class="mt-2 font-semibold tabular-nums">
                    de {{ formatMoney(goal.target)
                    }}{{ positive(goal.missing) ? `. Faltan ${formatMoney(goal.missing)}` : '. ¡Meta completa!' }}
                </p>
            </div>
        </template>

        <div class="columns">
            <section class="pt-6">
                <div class="h-3 bg-wash" aria-hidden="true">
                    <div class="h-full bg-space" :style="{ width: `${goal.percent}%` }" />
                </div>
                <p class="mt-3">{{ goalNote(goal, today) }}</p>
                <p v-if="positive(goal.used)" class="mt-1 tabular-nums">
                    Ya se usaron {{ formatMoney(goal.used)
                    }}<template v-if="!goal.closed"> y quedan apartados {{ formatMoney(goal.held) }}</template>.
                </p>
                <template v-if="!goal.closed">
                    <Link :href="`${url}/reservations/create`" class="btn-primary mt-6">Apartar dinero</Link>
                    <div class="mt-1.5 flex flex-wrap gap-x-6">
                        <Link
                            v-if="positive(mine)"
                            :href="`/w/${personalId}/movements/create?goal=${goal.id}`"
                            class="link"
                            >{{ isFamily ? 'Usar lo mío en un gasto' : 'Usarlo en un gasto' }}</Link
                        >
                        <Link
                            v-if="isFamily && positive(fund)"
                            :href="`/w/${workspace.id}/movements/create?goal=${goal.id}`"
                            class="link"
                            >Usar lo del hogar en un gasto</Link
                        >
                        <Link v-if="canRelease" :href="`${url}/reservations/create?release=1`" class="link"
                            >Sacar dinero</Link
                        >
                        <Link v-if="canManage" :href="`${url}/edit`" class="link">Editar meta</Link>
                    </div>
                </template>
            </section>
            <div class="pt-9 md:pt-6">
                <section v-if="isFamily && shares.length" class="mb-9">
                    <h2 class="section-title">Quién ha puesto</h2>
                    <ul>
                        <li v-for="(s, i) in shares" :key="i" class="row">
                            <span class="font-semibold">{{ s.fund ? 'Dinero del hogar' : s.name }}</span>
                            <span class="amount">{{ formatMoney(s.saved) }}</span>
                        </li>
                    </ul>
                </section>
                <section>
                    <h2 class="section-title">Lo que ha pasado</h2>
                    <ul>
                        <li v-for="e in entries" :key="e.id" class="row">
                            <span class="min-w-0 wrap-anywhere">
                                <span class="block font-semibold">{{ labels[e.kind] }}</span>
                                <span class="text-[15px] text-muted">{{ entryNote(e) }}</span>
                            </span>
                            <span class="amount">{{ signs[e.kind] }}{{ formatMoney(e.amount) }}</span>
                        </li>
                    </ul>
                    <p v-if="!entries.length" class="pt-3">Aún no hay dinero apartado.</p>
                </section>
            </div>
        </div>
    </AppLayout>
</template>
