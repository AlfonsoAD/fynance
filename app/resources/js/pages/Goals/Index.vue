<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import GoalRow from '@/components/GoalRow.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { formatMoney, sumMoney } from '@/lib/money';
import type { Goal, GoalHolding, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    goals: Goal[];
    elsewhere: GoalHolding[];
    cardHolds: { card_id: string; card: string; account_id: string; amount: string }[];
    short: { account: string; held: string; balance: string }[];
    canManage: boolean;
    today: string;
}>();

const base = computed(() => `/w/${props.workspace.id}`);
const isFamily = computed(() => props.workspace.kind === 'family');
const open = computed(() => props.goals.filter((g) => !g.closed));
const closed = computed(() => props.goals.filter((g) => g.closed));
const total = computed(() => formatMoney(sumMoney(open.value.map((g) => g.held))).split('.'));
const cards = computed(() => {
    const byCard = new Map<string, { id: string; name: string; amounts: string[] }>();
    for (const h of props.cardHolds) {
        const entry = byCard.get(h.card_id) ?? { id: h.card_id, name: h.card, amounts: [] };
        entry.amounts.push(h.amount);
        byCard.set(h.card_id, entry);
    }
    return [...byCard.values()];
});
const family = computed(() => {
    const byGoal = new Map<string, { id: string; workspace: string; name: string; amounts: string[] }>();
    for (const h of props.elsewhere) {
        const entry = byGoal.get(h.goal_id) ?? {
            id: h.goal_id,
            workspace: h.goal_workspace_id,
            name: h.goal,
            amounts: [],
        };
        entry.amounts.push(h.amount);
        byGoal.set(h.goal_id, entry);
    }
    return [...byGoal.values()];
});
</script>

<template>
    <AppLayout
        :title="isFamily ? 'Metas de la familia' : 'Tus metas'"
        :workspace="workspace"
        section="plan"
        :back="`${base}/plan`"
    >
        <template #hero>
            <div v-if="open.length" class="mt-4">
                <p class="font-semibold">Apartado</p>
                <p
                    class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,8vw,92px)]"
                >
                    {{ total[0] }}<small class="text-[0.5em] tracking-normal">.{{ total[1] }}</small>
                </p>
            </div>
            <p v-else class="mt-4 max-w-[560px] text-[24px] leading-tight font-extrabold">
                {{ isFamily ? '¿Para qué quieren juntar?' : '¿Para qué quieres juntar?' }}
            </p>
        </template>

        <div class="columns">
            <section class="pt-6">
                <ul v-if="open.length">
                    <GoalRow
                        v-for="goal in open"
                        :key="goal.id"
                        :goal="goal"
                        :href="`${base}/goals/${goal.id}`"
                        :today="today"
                    />
                </ul>
                <p v-else>
                    {{
                        isFamily
                            ? 'Unas vacaciones, un arreglo de la casa o un fondo de emergencia. Cada quien aparta de lo suyo y todos ven el avance.'
                            : 'Un viaje, una computadora o un fondo de emergencia. Apartar no es gastar: el dinero sigue en tu cuenta.'
                    }}
                </p>
                <Link v-if="canManage" :href="`${base}/goals/create`" class="btn-primary mt-6">Crear una meta</Link>
                <p v-else-if="!open.length" class="mt-3">Quien administra el hogar puede crear la primera.</p>
            </section>
            <div class="pt-3 md:pt-6">
                <section v-if="short.length" class="mb-9 max-md:pt-6">
                    <h2 class="section-title">Apartaste más de lo que hay</h2>
                    <ul>
                        <li v-for="s in short" :key="s.account" class="border-b border-line py-3.5">
                            <span class="block font-semibold">{{ s.account }}</span>
                            <span class="tabular-nums"
                                >Tiene {{ formatMoney(s.balance) }} y apartaste {{ formatMoney(s.held) }}. Saca dinero
                                de una meta o devuélvelo a la cuenta.</span
                            >
                        </li>
                    </ul>
                </section>
                <section v-if="cards.length" class="mb-9 max-md:pt-6">
                    <h2 class="section-title">Apartado para pagar tarjetas</h2>
                    <ul>
                        <li v-for="c in cards" :key="c.id">
                            <Link :href="`${base}/cards/${c.id}`" class="row group">
                                <span class="min-w-0 font-semibold wrap-anywhere group-hover:underline">{{
                                    c.name
                                }}</span>
                                <span class="amount">{{ formatMoney(sumMoney(c.amounts)) }}</span>
                            </Link>
                        </li>
                    </ul>
                    <p class="pt-3 text-[15px] text-muted">
                        Son compras de tus metas que todavía debes. Este apartado baja conforme pagas la tarjeta.
                    </p>
                </section>
                <section v-if="family.length" class="mb-9 max-md:pt-6">
                    <h2 class="section-title">Apartado para la familia</h2>
                    <ul>
                        <li v-for="g in family" :key="g.id">
                            <Link :href="`/w/${g.workspace}/goals/${g.id}`" class="row group">
                                <span class="min-w-0 font-semibold wrap-anywhere group-hover:underline">{{
                                    g.name
                                }}</span>
                                <span class="amount">{{ formatMoney(sumMoney(g.amounts)) }}</span>
                            </Link>
                        </li>
                    </ul>
                </section>
                <section v-if="closed.length" class="max-md:pt-6">
                    <h2 class="section-title">Cerradas</h2>
                    <ul>
                        <li v-for="g in closed" :key="g.id">
                            <Link :href="`${base}/goals/${g.id}`" class="row group">
                                <span class="min-w-0 font-semibold wrap-anywhere group-hover:underline">{{
                                    g.name
                                }}</span>
                                <span class="amount text-muted">{{ formatMoney(g.saved) }}</span>
                            </Link>
                        </li>
                    </ul>
                </section>
            </div>
        </div>
    </AppLayout>
</template>
