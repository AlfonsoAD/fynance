<script setup lang="ts">
import { Link, useForm, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { frequencies, hasCredit, owes, statusNote } from '@/lib/contributions';
import { dayMonth, shortDate } from '@/lib/dates';
import { formatMoney } from '@/lib/money';
import type { Contribution, ContributionPlan, ContributionStatus, SharedProps, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    statuses: ContributionStatus[];
    recent: Contribution[];
    plan: ContributionPlan | null;
    canManage: boolean;
    today: string;
    requestKey: string;
}>();

const page = usePage<SharedProps>();
const base = computed(() => `/w/${props.workspace.id}`);
const mine = computed(() => props.statuses.find((s) => s.user_id === page.props.user?.id));
const hero = computed(() => {
    const s = mine.value;
    if (!s) return null;
    if (owes(s)) return { label: 'Te falta aportar', amount: s.owed, note: `${statusNote(s, props.today)}.` };
    if (s.next_amount) {
        return { label: 'Tu próxima aportación', amount: s.next_amount, note: `Toca el ${dayMonth(s.next_on!)}.` };
    }
    return null;
});
const giveUrl = computed(() => `${base.value}/contributions/create${hero.value ? `?amount=${hero.value.amount}` : ''}`);

const dialog = ref<InstanceType<typeof ConfirmDialog>>();
const selected = ref<Contribution>();
const form = useForm({ key: '', reason: '' });
const error = computed(() => (form.errors as Record<string, string>).contribution);

function ask(contribution: Contribution) {
    selected.value = contribution;
    dialog.value?.open();
}

function cancel() {
    form.key = props.requestKey;
    form.post(`${base.value}/contributions/${selected.value!.id}/cancel`, { preserveScroll: true });
}
</script>

<template>
    <AppLayout title="Aportaciones" :workspace="workspace" section="plan" :back="`${base}/plan`">
        <template #hero>
            <div v-if="hero" class="mt-4">
                <p class="font-semibold">{{ hero.label }}</p>
                <p
                    class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,8vw,92px)]"
                >
                    {{ formatMoney(hero.amount).split('.')[0]
                    }}<small class="text-[0.5em] tracking-normal">.{{ formatMoney(hero.amount).split('.')[1] }}</small>
                </p>
                <p class="mt-2 font-semibold">{{ hero.note }}</p>
            </div>
            <p v-else class="mt-3 max-w-[560px] text-[19px] font-semibold">
                {{
                    plan
                        ? 'No tienes cuotas pendientes.'
                        : 'Aún no hay un acuerdo de cuotas. Pueden aportar de todos modos.'
                }}
            </p>
            <p v-if="mine && hasCredit(mine)" class="mt-2 font-semibold">
                Tienes {{ formatMoney(mine.credit) }} a favor.
            </p>
        </template>

        <div class="columns">
            <div class="pt-6">
                <Link :href="giveUrl" class="btn-primary">Aportar al hogar</Link>
                <Link v-if="canManage" :href="`${base}/contributions/create?received=1`" class="link mt-1.5"
                    >Registrar lo que alguien me dio</Link
                >
                <p v-if="error" role="alert" class="mt-4 font-semibold text-out">{{ error }}</p>
                <section class="mt-8">
                    <h2 class="section-title">Lo aportado</h2>
                    <ul>
                        <li v-for="c in recent" :key="c.id" class="row">
                            <span class="min-w-0 wrap-anywhere">
                                <span class="block font-semibold" :class="{ 'text-muted line-through': c.canceled }">{{
                                    c.name
                                }}</span>
                                <span class="text-[15px] text-muted"
                                    >{{ shortDate(c.occurred_on, today) }} · {{ c.fund
                                    }}{{ c.canceled ? ' · Anulada' : '' }}</span
                                >
                            </span>
                            <span class="flex items-center gap-5">
                                <span class="amount" :class="c.canceled ? 'text-muted line-through' : 'text-in'"
                                    >+{{ formatMoney(c.amount) }}</span
                                >
                                <button
                                    v-if="c.can_cancel"
                                    type="button"
                                    class="link"
                                    :aria-label="`Anular aportación de ${c.name}, ${formatMoney(c.amount)}`"
                                    :disabled="form.processing"
                                    @click="ask(c)"
                                >
                                    Anular
                                </button>
                            </span>
                        </li>
                    </ul>
                    <p v-if="!recent.length" class="pt-3">Aún no hay aportaciones.</p>
                </section>
            </div>

            <div class="grid gap-9 pt-9 md:pt-6">
                <section>
                    <h2 class="section-title">Cómo vamos</h2>
                    <ul>
                        <li v-for="s in statuses" :key="s.member_id" class="row">
                            <span>
                                <span class="block font-semibold">{{ s.name }}</span>
                                <span class="text-[15px] text-muted">{{ statusNote(s, today) }}</span>
                            </span>
                            <span v-if="owes(s)" class="amount">Faltan {{ formatMoney(s.owed) }}</span>
                        </li>
                    </ul>
                </section>
                <section>
                    <h2 class="section-title">El acuerdo</h2>
                    <template v-if="plan">
                        <p class="pt-3">
                            {{ frequencies.find((f) => f.value === plan!.frequency)?.label
                            }}{{ plan.total_target ? `, ${formatMoney(plan.total_target)} entre todos` : '' }}
                        </p>
                        <ul class="mt-1">
                            <li v-for="share in plan.shares" :key="share.member_id" class="row">
                                <span class="font-semibold">{{ share.name }}</span>
                                <span class="amount">{{ formatMoney(share.amount) }}</span>
                            </li>
                        </ul>
                    </template>
                    <p v-else class="pt-3">
                        {{
                            canManage
                                ? 'Decidan cuánto pone cada quien y cada cuándo.'
                                : 'Quien administra el hogar puede registrarlo.'
                        }}
                    </p>
                    <Link v-if="canManage" :href="`${base}/agreement`" class="link">{{
                        plan ? 'Cambiar acuerdo' : 'Hacer un acuerdo'
                    }}</Link>
                </section>
            </div>
        </div>
        <ConfirmDialog ref="dialog" title="¿Anular esta aportación?" action="Sí, anular" @confirm="cancel">
            {{
                selected?.received
                    ? 'El dinero saldrá del fondo del hogar y la cuota volverá a quedar pendiente.'
                    : 'El dinero volverá a tu cuenta personal y la cuota volverá a quedar pendiente.'
            }}
        </ConfirmDialog>
    </AppLayout>
</template>
