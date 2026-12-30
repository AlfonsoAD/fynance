<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import MovementRow from '@/components/MovementRow.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { cardStatus, dueText } from '@/lib/cards';
import { dayMonth } from '@/lib/dates';
import { formatMoney, parseMoney } from '@/lib/money';
import type { Card, Movement, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    card: Card;
    recent: Movement[];
    canManage: boolean;
    today: string;
}>();

const base = computed(() => `/w/${props.workspace.id}`);
const url = computed(() => `${base.value}/cards/${props.card.id}`);
const cycle = computed(() => props.card.cycle);
const status = computed(() => cardStatus(props.card, props.today));
const amountDue = computed(() => cycle.value?.remaining && formatMoney(cycle.value.remaining).split('.'));
const payUrl = computed(() => {
    const amount = ['due', 'late'].includes(status.value) ? `&amount=${cycle.value!.remaining}` : '';
    return `${base.value}/movements/create?type=transfer&to=${props.card.id}${amount}`;
});
const rows = computed(() => {
    const c = cycle.value;
    if (!c) return [];
    return [
        [`Al corte del ${dayMonth(c.closed_on)}`, c.statement === null ? 'Falta el dato' : formatMoney(c.statement)],
        ['Pagado después del corte', formatMoney(c.paid)],
        ['Compras después del corte', formatMoney(c.purchases)],
        ['Próximo corte', dayMonth(c.next_closes_on)],
    ];
});

const editingDates = ref(false);
const dates = useForm({
    closing_day: String(props.card.settings?.closing_day ?? ''),
    payment_days: String(props.card.settings?.payment_days ?? 20),
});
const saveDates = () => dates.put(url.value, { preserveScroll: true, onSuccess: () => (editingDates.value = false) });

const editingStatement = ref(false);
const amount = ref('');
const statement = useForm({ closed_on: '', amount: '' });

function saveStatement() {
    const value = parseMoney(amount.value);
    if (value === null || value.startsWith('-')) {
        statement.setError('amount', 'Escribe el monto. Por ejemplo: 1,250.50. Si no debes nada, escribe 0.');
        return;
    }
    statement.amount = value;
    statement.closed_on = cycle.value!.closed_on;
    statement.post(`${url.value}/statement`, {
        preserveScroll: true,
        onSuccess: () => {
            editingStatement.value = false;
            amount.value = '';
        },
    });
}
</script>

<template>
    <AppLayout :title="card.name" :workspace="workspace" section="plan" :back="`${base}/plan`">
        <template #hero>
            <div v-if="amountDue" class="mt-4">
                <p class="font-semibold">Para no pagar intereses</p>
                <p
                    class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,8vw,92px)]"
                >
                    {{ amountDue[0] }}<small class="text-[0.5em] tracking-normal">.{{ amountDue[1] }}</small>
                </p>
                <p class="mt-2 font-semibold">
                    {{ status === 'covered' ? 'No queda nada por pagar de este corte.' : dueText(card, today) }}
                </p>
                <p v-if="!cycle?.confirmed" class="mt-1">Es un cálculo con lo que has registrado.</p>
            </div>
            <p v-else class="mt-3 max-w-[560px] text-[19px] font-semibold">
                {{
                    status === 'unset'
                        ? 'Agrega su fecha de corte para saber cuánto y cuándo pagar.'
                        : `Falta el monto de tu estado de cuenta. ${dueText(card, today)}`
                }}
            </p>
        </template>

        <div class="columns">
            <div class="pt-6">
                <Link :href="payUrl" class="btn-primary">Pagar tarjeta</Link>
                <dl class="mt-4">
                    <div class="flex justify-between gap-5 border-b border-line py-3.5">
                        <dt class="font-semibold">Debes hoy en total</dt>
                        <dd class="amount">{{ formatMoney(card.balance) }}</dd>
                    </div>
                    <div
                        v-for="[label, value] in rows"
                        :key="label"
                        class="flex justify-between gap-5 border-b border-line py-3.5"
                    >
                        <dt class="text-muted">{{ label }}</dt>
                        <dd class="text-right font-semibold tabular-nums">{{ value }}</dd>
                    </div>
                </dl>
                <section class="mt-9">
                    <div class="section-title flex items-baseline justify-between">
                        <h2>Movimientos</h2>
                        <Link
                            :href="`${base}/history?account=${card.id}`"
                            class="text-[17px] font-semibold underline underline-offset-4"
                            >Ver todo</Link
                        >
                    </div>
                    <ul>
                        <MovementRow
                            v-for="movement in recent"
                            :key="movement.id"
                            :movement="movement"
                            :workspace="workspace"
                            :today="today"
                            show-date
                        />
                    </ul>
                    <p v-if="!recent.length" class="pt-3">Aún no hay movimientos con esta tarjeta.</p>
                </section>
            </div>

            <div
                class="grid gap-9 pt-9 md:pt-6"
                :class="{ 'max-md:order-first': canManage && ['unset', 'unknown'].includes(status) }"
            >
                <section v-if="cycle">
                    <h2 class="section-title">Tu estado de cuenta</h2>
                    <form
                        v-if="canManage && (editingStatement || status === 'unknown')"
                        class="mt-5 grid gap-5"
                        @submit.prevent="saveStatement"
                    >
                        <TextField
                            v-model="amount"
                            label="Pago para no generar intereses"
                            inputmode="decimal"
                            autocomplete="off"
                            required
                            placeholder="0.00"
                            :hint="
                                status === 'unknown'
                                    ? `Está en tu estado de cuenta del ${dayMonth(cycle.closed_on)}. Si ya pagaste una parte antes de usar la app, réstala.`
                                    : `Está en tu estado de cuenta del ${dayMonth(cycle.closed_on)}.`
                            "
                            :error="statement.errors.amount"
                        />
                        <button class="btn-secondary" :disabled="statement.processing">
                            {{ statement.processing ? 'Guardando…' : 'Guardar monto' }}
                        </button>
                        <button
                            v-if="status !== 'unknown'"
                            type="button"
                            class="link justify-self-start"
                            @click="editingStatement = false"
                        >
                            Cancelar
                        </button>
                    </form>
                    <template v-else>
                        <p class="mt-3">
                            {{
                                cycle.confirmed
                                    ? 'Usamos el monto que escribiste de tu estado de cuenta.'
                                    : status === 'unknown'
                                      ? 'Quien administra puede escribir el monto.'
                                      : 'Si tienes meses sin intereses, el banco puede pedirte otra cantidad. Escríbela y usaremos esa.'
                            }}
                        </p>
                        <button v-if="canManage" type="button" class="link" @click="editingStatement = true">
                            {{ cycle.confirmed ? 'Cambiar monto' : 'Escribir el monto del banco' }}
                        </button>
                    </template>
                </section>

                <section>
                    <h2 class="section-title">Fechas</h2>
                    <form
                        v-if="canManage && (editingDates || !card.settings)"
                        class="mt-5 grid gap-5"
                        @submit.prevent="saveDates"
                    >
                        <TextField
                            v-model="dates.closing_day"
                            label="¿Qué día del mes corta?"
                            type="number"
                            inputmode="numeric"
                            min="1"
                            max="31"
                            required
                            hint="Si corta el último día del mes, escribe 31."
                            :error="dates.errors.closing_day"
                        />
                        <TextField
                            v-model="dates.payment_days"
                            label="¿Cuántos días te dan para pagar?"
                            type="number"
                            inputmode="numeric"
                            min="1"
                            max="27"
                            required
                            hint="Cuéntalos desde el corte hasta la fecha límite de pago. Lo usual son 20."
                            :error="dates.errors.payment_days"
                        />
                        <button class="btn-secondary" :disabled="dates.processing">
                            {{ dates.processing ? 'Guardando…' : 'Guardar fechas' }}
                        </button>
                        <button
                            v-if="card.settings"
                            type="button"
                            class="link justify-self-start"
                            @click="editingDates = false"
                        >
                            Cancelar
                        </button>
                    </form>
                    <template v-else>
                        <p class="mt-3">
                            {{
                                card.settings
                                    ? `Corta el día ${card.settings.closing_day} y tienes ${card.settings.payment_days} días para pagar.`
                                    : 'Quien administra puede agregar las fechas.'
                            }}
                        </p>
                        <button v-if="canManage" type="button" class="link" @click="editingDates = true">
                            Cambiar fechas
                        </button>
                    </template>
                </section>
            </div>
        </div>
    </AppLayout>
</template>
