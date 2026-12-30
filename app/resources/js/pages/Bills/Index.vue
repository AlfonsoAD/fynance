<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { cadenceLabel, dueNote, inCurrency } from '@/lib/bills';
import { dayMonth, daysBetween, shortDate } from '@/lib/dates';
import { formatMoney } from '@/lib/money';
import type { Occurrence, Schedule, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    open: Occurrence[];
    paid: Occurrence[];
    schedules: Schedule[];
    canManage: boolean;
    totals: { MXN: string; USD: string };
    today: string;
}>();

const base = computed(() => `/w/${props.workspace.id}`);
const groups = computed(() => {
    const within = (from: number, to: number) =>
        props.open.filter((o) => {
            const days = daysBetween(props.today, o.due_on);
            return days >= from && days <= to;
        });
    return [
        { title: 'Vencidos', items: within(-Infinity, -1) },
        { title: 'En los próximos 7 días', items: within(0, 7) },
        { title: 'Más adelante', items: within(8, Infinity) },
    ].filter((g) => g.items.length);
});
const hasDollars = computed(() => props.open.some((o) => o.currency === 'USD'));
</script>

<template>
    <AppLayout title="Próximos pagos" :workspace="workspace" section="plan" :back="`${base}/plan`">
        <template #hero>
            <div v-if="open.length" class="mt-4">
                <p class="font-semibold">Por pagar en los próximos 30 días</p>
                <p
                    class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,8vw,92px)]"
                >
                    {{ formatMoney(totals.MXN).split('.')[0]
                    }}<small class="text-[0.5em] tracking-normal">.{{ formatMoney(totals.MXN).split('.')[1] }}</small>
                </p>
                <p v-if="hasDollars" class="mt-2 font-semibold">Y {{ inCurrency(totals.USD, 'USD') }} aparte.</p>
            </div>
            <p v-else class="mt-3 text-[19px] font-semibold">Nada por pagar en los próximos 30 días.</p>
        </template>

        <div class="columns">
            <div>
                <section v-for="group in groups" :key="group.title" class="pt-7">
                    <h2 class="section-title">{{ group.title }}</h2>
                    <ul>
                        <li v-for="o in group.items" :key="o.id">
                            <Link :href="`${base}/due/${o.id}`" class="row group">
                                <span class="min-w-0 wrap-anywhere">
                                    <span class="block font-semibold group-hover:underline">{{ o.name }}</span>
                                    <span
                                        class="text-[15px]"
                                        :class="o.due_on < today ? 'font-semibold text-out' : 'text-muted'"
                                        >{{ dueNote(o, today) }}</span
                                    >
                                </span>
                                <span class="amount">{{ inCurrency(o.remaining, o.currency) }}</span>
                            </Link>
                        </li>
                    </ul>
                </section>
                <p v-if="!open.length" class="pt-7">
                    {{
                        schedules.length
                            ? 'Cuando se acerque una fecha, aparecerá aquí.'
                            : 'Agrega la renta, la luz o tus suscripciones para que no se te pasen.'
                    }}
                </p>
                <section v-if="paid.length" class="pt-9">
                    <h2 class="section-title">Pagados hace poco</h2>
                    <ul>
                        <li v-for="o in paid" :key="o.id">
                            <Link :href="`${base}/due/${o.id}`" class="row group">
                                <span class="min-w-0 wrap-anywhere">
                                    <span class="block font-semibold group-hover:underline">{{ o.name }}</span>
                                    <span class="text-[15px] text-muted"
                                        >Pagado {{ shortDate(o.paid_on!, today).toLowerCase() }}</span
                                    >
                                </span>
                                <span class="amount text-muted">{{ inCurrency(o.amount, o.currency) }}</span>
                            </Link>
                        </li>
                    </ul>
                </section>
            </div>
            <section class="pt-9 md:pt-7">
                <h2 class="section-title">Los que se repiten</h2>
                <ul>
                    <li v-for="s in schedules" :key="s.id">
                        <component
                            :is="canManage ? Link : 'div'"
                            :href="canManage ? `${base}/bills/${s.id}/edit` : undefined"
                            class="row group"
                        >
                            <span class="min-w-0 wrap-anywhere">
                                <span class="block font-semibold" :class="{ 'group-hover:underline': canManage }">{{
                                    s.name
                                }}</span>
                                <span class="text-[15px] text-muted"
                                    >{{ cadenceLabel(s)
                                    }}{{ s.next_on ? ` · Sigue el ${dayMonth(s.next_on)}` : '' }}</span
                                >
                            </span>
                            <span class="amount">{{ inCurrency(s.amount, s.currency) }}</span>
                        </component>
                    </li>
                </ul>
                <p v-if="!schedules.length" class="pt-3">Aún no hay ninguno.</p>
                <Link v-if="canManage" :href="`${base}/bills/create`" class="btn-primary mt-5">Agregar un pago</Link>
            </section>
        </div>
    </AppLayout>
</template>
