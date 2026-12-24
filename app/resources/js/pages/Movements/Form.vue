<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, onMounted, ref, watch } from 'vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { formatMoney, parseMoney } from '@/lib/money';
import type { Movement, MovementType, Workspace } from '@/types';

interface Option {
    id: string;
    name: string;
    kind: string;
}

const props = defineProps<{
    workspace: Workspace;
    type: MovementType;
    options: { accounts: Option[]; categories: Option[]; last_used: string | null };
    original: Movement | null;
    today: string;
    requestKey: string;
}>();

const preset = new URLSearchParams(window.location.search);
const presetAmount = parseMoney(preset.get('amount') ?? '');

const base = `/w/${props.workspace.id}`;
const back = props.original ? `${base}/movements/${props.original.id}` : base;
const texts = {
    expense: {
        title: props.workspace.kind === 'family' ? 'Gasto del hogar' : 'Gasto personal',
        amount: '¿Cuánto pagaste?',
        account: '¿Con qué pagaste?',
        category: '¿En qué?',
        save: 'Guardar gasto',
    },
    income: {
        title: 'Ingreso',
        amount: '¿Cuánto recibiste?',
        account: '¿Dónde lo recibiste?',
        category: '¿De dónde vino?',
        save: 'Guardar ingreso',
    },
    refund: {
        title: 'Devolución',
        amount: '¿Cuánto te devolvieron?',
        account: '¿A dónde volvió el dinero?',
        category: '¿De qué compra?',
        save: 'Guardar devolución',
    },
    transfer: {
        title: 'Mover dinero',
        amount: '¿Cuánto vas a mover?',
        account: '¿De dónde sale?',
        category: '',
        save: 'Mover dinero',
    },
}[props.type];

const toChoices = (list: Option[]) => list.map((o) => ({ value: o.id, label: o.name }));
const sources = toChoices(
    props.options.accounts.filter((a) => ['expense', 'refund'].includes(props.type) || a.kind === 'asset'),
);
const targets = toChoices(props.options.accounts);
const categories = toChoices(
    props.options.categories.filter((c) => c.kind === (props.type === 'income' ? 'income' : 'expense')),
);

const moneyIn = props.type === 'income' || props.type === 'refund';
const original = props.original;
const known = (list: { value: string }[], id?: string | null) => (id && list.some((o) => o.value === id) ? id : '');
const initialCategory = known(
    categories,
    original ? (moneyIn ? original.credit_id : original.debit_id) : preset.get('category'),
);

const amount = ref(
    original ? formatMoney(original.amount).slice(1) : presetAmount ? formatMoney(presetAmount).slice(1) : '',
);
const amountInput = ref<HTMLInputElement>();
const showAll = ref(categories.findIndex((c) => c.value === initialCategory) > 4);
const showDetails = ref(!!original?.memo);
const failure = ref('');
const form = useForm({
    key: props.requestKey,
    type: props.type,
    amount: '',
    account: original
        ? known(sources, moneyIn ? original.debit_id : original.credit_id)
        : known(sources, preset.get('account')) || known(sources, props.options.last_used) || (sources[0]?.value ?? ''),
    category: initialCategory,
    to: known(targets, original?.debit_id ?? preset.get('to')),
    date: original?.occurred_on ?? props.today,
    memo: original?.memo ?? '',
});
const visibleCategories = computed(() => (showAll.value ? categories : categories.slice(0, 5)));
const movementError = computed(() => (form.errors as Record<string, string>).movement);

onMounted(() => amountInput.value?.focus());

watch(
    () => [form.category, form.account, form.to],
    () => form.clearErrors('category', 'account', 'to'),
);

function submit() {
    if (form.processing) return;
    form.clearErrors();
    failure.value = '';
    const value = parseMoney(amount.value);
    if (value === null) {
        form.setError(
            'amount',
            amount.value.trim() ? 'Revisa el monto. Por ejemplo: 250 o 1,250.50' : 'Escribe cuánto fue.',
        );
        amountInput.value?.focus();
        return;
    }
    if (!navigator.onLine) {
        failure.value = 'Sin conexión. No se registró todavía. Tus datos siguen aquí.';
        return;
    }
    form.amount = value;
    const unknown = () => {
        failure.value = 'No sabemos si se guardó. Vuelve a intentarlo: no se registrará dos veces.';
        return false;
    };
    form.submit(original ? 'put' : 'post', original ? `${base}/movements/${original.id}` : `${base}/movements`, {
        onNetworkError: unknown,
        onHttpException: unknown,
    });
}
</script>

<template>
    <AppLayout
        :title="original ? `Corregir: ${texts.title.toLowerCase()}` : texts.title"
        :workspace="workspace"
        section="home"
        :back="back"
        focused
    >
        <template #hero>
            <div class="mt-4 max-w-[560px]">
                <label for="amount" class="font-semibold">{{ texts.amount }}</label>
                <div
                    class="mt-1 flex items-baseline gap-2 border-b-[3px] border-ink focus-within:shadow-[0_3px_0_var(--color-ink)]"
                >
                    <span aria-hidden="true" class="text-[34px] font-extrabold md:text-[44px]">$</span>
                    <input
                        id="amount"
                        ref="amountInput"
                        v-model="amount"
                        form="movement"
                        inputmode="decimal"
                        autocomplete="off"
                        placeholder="0.00"
                        :aria-invalid="!!form.errors.amount"
                        aria-describedby="amount-error"
                        class="w-full min-w-0 flex-1 bg-transparent py-1 text-[clamp(40px,14vw,56px)] leading-[1.1] font-extrabold tracking-[-0.03em] outline-0 placeholder:text-ink/40 md:text-[72px]"
                    />
                    <small>MXN</small>
                </div>
                <p id="amount-error" role="alert" class="mt-2 font-extrabold empty:hidden">{{ form.errors.amount }}</p>
            </div>
        </template>

        <form id="movement" class="columns" @submit.prevent="submit">
            <div>
                <div v-if="type !== 'transfer'" class="mt-6">
                    <ChoiceGroup
                        v-model="form.category"
                        :label="texts.category"
                        :options="visibleCategories"
                        :error="form.errors.category"
                    />
                    <button v-if="!showAll && categories.length > 5" type="button" class="link" @click="showAll = true">
                        Ver todas
                    </button>
                </div>
                <Link v-if="type === 'income' && !original" :href="`${base}/movements/create?type=refund`" class="link"
                    >Me devolvieron una compra</Link
                >
                <ChoiceGroup
                    v-model="form.account"
                    class="mt-6"
                    :label="texts.account"
                    :options="sources"
                    :error="form.errors.account"
                />
                <ChoiceGroup
                    v-if="type === 'transfer'"
                    v-model="form.to"
                    class="mt-6"
                    label="¿A dónde va?"
                    :options="targets"
                    :error="form.errors.to"
                />
            </div>
            <div class="mt-6">
                <TextField
                    v-model="form.date"
                    label="Fecha"
                    type="date"
                    :max="today"
                    required
                    :error="form.errors.date"
                />
                <div v-if="showDetails" class="mt-6">
                    <TextField v-model="form.memo" label="Nota" maxlength="200" autofocus :error="form.errors.memo" />
                </div>
                <button v-else type="button" class="link mt-2" @click="showDetails = true">Añadir una nota</button>
                <div
                    class="fixed inset-x-0 bottom-0 z-10 bg-white px-5 pt-3 pb-[max(14px,env(safe-area-inset-bottom))] md:static md:px-0 md:pt-5"
                >
                    <p role="alert" class="mb-2.5 font-semibold text-out empty:hidden">
                        {{ failure || movementError }}
                    </p>
                    <button class="btn-primary" :disabled="form.processing" :aria-busy="form.processing">
                        {{ form.processing ? 'Guardando…' : original ? 'Guardar corrección' : texts.save }}
                    </button>
                </div>
            </div>
        </form>
    </AppLayout>
</template>
