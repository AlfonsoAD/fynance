<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';
import AmountField from '@/components/AmountField.vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import SaveBar from '@/components/SaveBar.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { heldChoices } from '@/lib/goals';
import { conceptChoices } from '@/lib/movements';
import { compareMoney, formatMoney, parseMoney, subtractMoney } from '@/lib/money';
import { editableAmount, useMoneyForm } from '@/lib/moneyForm';
import type { Concept, GoalHolding, GoalOption, Movement, MovementType, Workspace } from '@/types';

interface Option {
    id: string;
    name: string;
    kind: string;
}

const props = defineProps<{
    workspace: Workspace;
    type: MovementType;
    options: {
        accounts: Option[];
        categories: Option[];
        concepts: Concept[];
        goals: GoalOption[];
        holdings: GoalHolding[];
        last_used: string | null;
    };
    budgetLeft: Record<string, string>;
    original: Movement | null;
    today: string;
    requestKey: string;
}>();

const preset = new URLSearchParams(window.location.search);

const base = `/w/${props.workspace.id}`;
const back = props.original ? `${base}/movements/${props.original.id}` : base;
const saveHere = `Guardar en ${props.workspace.kind === 'family' ? 'Familia' : 'Personal'}`;
const texts = {
    expense: {
        title: props.workspace.kind === 'family' ? 'Gasto del hogar' : 'Gasto personal',
        amount: '¿Cuánto pagaste?',
        account: '¿Con qué pagaste?',
        category: '¿En qué?',
        save: saveHere,
    },
    income: {
        title: 'Ingreso',
        amount: '¿Cuánto recibiste?',
        account: '¿Dónde lo recibiste?',
        category: '¿De dónde vino?',
        save: saveHere,
    },
    refund: {
        title: 'Devolución',
        amount: '¿Cuánto te devolvieron?',
        account: '¿A dónde volvió el dinero?',
        category: '¿De qué compra?',
        save: saveHere,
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

const amountField = ref<InstanceType<typeof AmountField>>();
const showAll = ref(categories.findIndex((c) => c.value === initialCategory) > 4);
const showDetails = ref(!!original?.memo);
const form = useForm({
    key: props.requestKey,
    type: props.type,
    amount: '',
    account: original
        ? known(sources, moneyIn ? original.debit_id : original.credit_id)
        : known(sources, preset.get('account')) || known(sources, props.options.last_used) || (sources[0]?.value ?? ''),
    category: initialCategory,
    concept: original?.concept_id ?? preset.get('concept') ?? '',
    goal: (original ? original.goal_id : preset.get('goal')) ?? '',
    to: known(targets, original?.debit_id ?? preset.get('to')),
    date: original?.occurred_on ?? props.today,
    memo: original?.memo ?? '',
});
const { amount, failure, send } = useMoneyForm(
    form,
    editableAmount(original?.amount ?? parseMoney(preset.get('amount') ?? '')),
);
const goalQuestion = {
    expense: '¿Usas dinero de una meta?',
    refund: '¿Regresa a una meta?',
    transfer: '¿Es dinero de una meta?',
    income: '',
}[props.type];
const goals = computed(() => {
    const list = goalChoices();
    const own = original?.goal_id;
    const canKeep = props.type !== 'transfer' || (form.account === original?.credit_id && movesToAsset.value);
    if (own && canKeep && !list.some((g) => g.value === own)) list.unshift({ value: own, label: original.goal });
    return list.length ? [{ value: '', label: 'No' }, ...list] : [];
});
const movesToAsset = computed(() => props.options.accounts.some((a) => a.id === form.to && a.kind === 'asset'));

function goalChoices() {
    if (props.type === 'expense') return heldChoices(props.options.goals);
    if (props.type === 'refund')
        return props.options.goals
            .filter((g) => compareMoney(g.used, '0.00') > 0)
            .map((g) => ({ value: g.id, label: g.name }));
    if (props.type !== 'transfer' || !movesToAsset.value) return [];
    return props.options.holdings
        .filter((h) => h.account_id === form.account)
        .map((h) => ({ value: h.goal_id, label: `${h.goal} (${formatMoney(h.amount)})` }));
}

const visibleCategories = computed(() => (showAll.value ? categories : categories.slice(0, 5)));
const concepts = computed(() => conceptChoices(props.options.concepts, form.category, original));
const overBudget = computed(() => {
    const left = props.budgetLeft[form.category];
    const spending = parseMoney(amount.value);
    if (!left || !spending || form.date.slice(0, 7) !== props.today.slice(0, 7)) return '';
    const after = subtractMoney(left, spending);
    if (compareMoney(spending, '0.00') <= 0 || compareMoney(after, '0.00') >= 0) return '';
    const name = categories.find((c) => c.value === form.category)?.label;
    return `Con este gasto, ${name} supera su presupuesto por ${formatMoney(after.slice(1))}. Puedes guardarlo de todos modos.`;
});
const movementError = computed(() => (form.errors as Record<string, string>).movement);

watch(
    goals,
    (list) => {
        if (!list.some((g) => g.value === form.goal)) form.goal = '';
    },
    { immediate: true },
);
watch(
    () => form.category,
    () => {
        form.concept = '';
        form.clearErrors('concept');
    },
);
watch(
    () => [form.category, form.account, form.to, form.goal],
    () => form.clearErrors('category', 'account', 'to', 'goal'),
);

function submit() {
    const sent = send(original ? 'put' : 'post', original ? `${base}/movements/${original.id}` : `${base}/movements`);
    if (!sent) amountField.value?.focus();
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
            <AmountField
                v-if="options.accounts.length"
                ref="amountField"
                v-model="amount"
                form="movement"
                :label="texts.amount"
                :error="form.errors.amount"
            />
        </template>

        <div v-if="!options.accounts.length" class="max-w-[560px] pt-6">
            <template v-if="workspace.role !== 'member'">
                <p>Primero agrega dónde está el dinero.</p>
                <Link :href="`${base}/accounts`" class="btn-primary mt-5">Agregar una cuenta</Link>
            </template>
            <p v-else>Quien administra el hogar todavía no agrega una cuenta.</p>
        </div>
        <form v-else id="movement" class="columns" @submit.prevent="submit">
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
                    <p role="status" class="font-semibold tabular-nums" :class="{ 'mt-3': overBudget }">
                        {{ overBudget }}
                    </p>
                    <ChoiceGroup
                        v-if="concepts.length"
                        v-model="form.concept"
                        class="mt-6"
                        label="¿Cuál?"
                        :options="concepts"
                        :error="form.errors.concept"
                    />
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
                <ChoiceGroup
                    v-if="goals.length"
                    v-model="form.goal"
                    class="mb-6"
                    :label="goalQuestion"
                    :options="goals"
                    :error="form.errors.goal"
                />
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
                <SaveBar
                    :label="original ? 'Guardar corrección' : texts.save"
                    :processing="form.processing"
                    :error="failure || movementError"
                />
            </div>
        </form>
    </AppLayout>
</template>
