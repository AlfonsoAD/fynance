<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';
import AmountField from '@/components/AmountField.vue';
import SaveBar from '@/components/SaveBar.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { shortDate } from '@/lib/dates';
import { compareMoney, formatMoney, parseMoney, subtractMoney } from '@/lib/money';
import { useMoneyForm } from '@/lib/moneyForm';
import type { Account, Reconciliation, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    account: Account;
    book: string;
    date: string;
    since: string;
    today: string;
    recent: Reconciliation[];
    requestKey: string;
}>();

const base = computed(() => `/w/${props.workspace.id}/accounts`);
const url = computed(() => `${base.value}/${props.account.id}/check`);
const isDebt = computed(() => ['credit', 'debt'].includes(props.account.subtype));
const form = useForm({ key: props.requestKey, date: props.date, book: props.book, amount: '', observed: '', note: '' });
const { amount, failure, send } = useMoneyForm(form);
const amountField = ref<InstanceType<typeof AmountField>>();
const difference = computed(() => {
    const observed = parseMoney(amount.value);
    return observed === null ? null : subtractMoney(observed, props.book);
});
const matches = computed(() => difference.value !== null && compareMoney(difference.value, '0.00') === 0);

watch(
    () => form.date,
    (date) => {
        if (date && date !== props.date) {
            router.get(
                url.value,
                { date },
                { only: ['book', 'date'], preserveState: true, preserveScroll: true, replace: true },
            );
        }
    },
);
watch(
    () => props.requestKey,
    () => {
        amount.value = '';
        form.note = '';
    },
);

function submit() {
    form.key = props.requestKey;
    form.book = props.book;
    form.observed = parseMoney(amount.value) ?? '';
    if (!send('post', url.value)) amountField.value?.focus();
}
</script>

<template>
    <AppLayout :title="`Revisar ${account.name}`" :workspace="workspace" section="more" :back="base" focused>
        <template #hero>
            <AmountField
                ref="amountField"
                v-model="amount"
                form="check"
                :label="isDebt ? '¿Cuánto debes de verdad?' : '¿Cuánto hay de verdad?'"
                :error="form.errors.amount || form.errors.observed"
            />
        </template>
        <form id="check" class="columns" @submit.prevent="submit">
            <div class="grid content-start gap-6 pt-6">
                <dl>
                    <div class="row">
                        <dt>Según la app</dt>
                        <dd class="amount">{{ formatMoney(book) }}</dd>
                    </div>
                    <div v-if="difference !== null && !matches" class="row" aria-live="polite">
                        <dt class="font-semibold">
                            {{ difference.startsWith('-') ? 'Hay menos de lo registrado' : 'Hay más de lo registrado' }}
                        </dt>
                        <dd class="amount">{{ formatMoney(difference.replace('-', '')) }}</dd>
                    </div>
                </dl>
                <p v-if="matches" class="font-semibold text-in" aria-live="polite">Coincide.</p>
                <template v-else-if="difference !== null">
                    <p>
                        Primero busca si falta un movimiento. Si no lo encuentras, guarda la diferencia como un ajuste:
                        no cuenta como gasto ni como ingreso.
                    </p>
                    <TextField
                        v-model="form.note"
                        label="¿Por qué no coincide?"
                        maxlength="200"
                        required
                        placeholder="No encontré la diferencia"
                        :error="form.errors.note"
                    />
                </template>
                <TextField
                    v-model="form.date"
                    label="Saldo al cierre del"
                    type="date"
                    :min="since"
                    :max="today"
                    required
                    :error="form.errors.date"
                />
                <SaveBar
                    :label="difference === null || matches ? 'Guardar revisión' : 'Guardar ajuste'"
                    :processing="form.processing"
                    :error="failure"
                />
            </div>
            <section class="pt-9 max-md:pb-6 md:pt-6">
                <h2 class="section-title">Revisiones anteriores</h2>
                <ul>
                    <li v-for="r in recent" :key="r.id" class="row">
                        <span class="min-w-0 wrap-anywhere">
                            <span class="block font-semibold">{{
                                compareMoney(r.book, r.observed) === 0
                                    ? 'Coincidió'
                                    : `Ajuste de ${formatMoney(subtractMoney(r.observed, r.book))}`
                            }}</span>
                            <span class="text-[15px] text-muted">{{
                                [shortDate(r.as_of, today), workspace.kind === 'family' && r.author, r.note]
                                    .filter(Boolean)
                                    .join(' · ')
                            }}</span>
                        </span>
                        <span class="amount">{{ formatMoney(r.observed) }}</span>
                    </li>
                </ul>
                <p v-if="!recent.length" class="pt-3">Aún no revisas esta cuenta.</p>
            </section>
        </form>
    </AppLayout>
</template>
