<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, nextTick, ref, watch } from 'vue';
import AmountField from '@/components/AmountField.vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import RecentDate from '@/components/RecentDate.vue';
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
    shortcuts: {
        frequent: { category_id: string; concept_id: string | null; account_id: string }[];
        notes: { category_id: string; text: string }[];
    };
    original: Movement | null;
    repeated: Movement | null;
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
const source = original ?? props.repeated;
const known = (list: { value: string }[], id?: string | null) => (id && list.some((o) => o.value === id) ? id : '');
const initialCategory = known(
    categories,
    source ? (moneyIn ? source.credit_id : source.debit_id) : preset.get('category'),
);

function knownConcept(id?: string | null) {
    return props.options.concepts.some((c) => c.id === id) ? id! : '';
}

// Several receipts of one day are usually recorded together.
function presetDate() {
    const date = preset.get('date') ?? '';
    return /^\d{4}-\d{2}-\d{2}$/.test(date) && date <= props.today ? date : props.today;
}

const amountField = ref<InstanceType<typeof AmountField>>();
const showAll = ref(categories.findIndex((c) => c.value === initialCategory) > 4);
const showDetails = ref(!!source?.memo);
const form = useForm({
    key: props.requestKey,
    type: props.type,
    amount: '',
    account:
        known(sources, source ? (moneyIn ? source.debit_id : source.credit_id) : preset.get('account')) ||
        (original ? '' : known(sources, props.options.last_used) || (sources[0]?.value ?? '')),
    category: initialCategory,
    concept: original?.concept_id ?? knownConcept(props.repeated?.concept_id ?? preset.get('concept')),
    goal: (original ? original.goal_id : preset.get('goal')) ?? '',
    to: known(targets, source?.debit_id ?? preset.get('to')),
    date: original?.occurred_on ?? presetDate(),
    memo: source?.memo ?? '',
    another: false,
});
const { amount, failure, send } = useMoneyForm(
    form,
    editableAmount(source?.amount ?? parseMoney(preset.get('amount') ?? '')),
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
const labelOf = (list: { value: string; label: string }[], id: string) => list.find((o) => o.value === id)?.label;
const frequent = original
    ? []
    : props.shortcuts.frequent
          .filter((f) => known(categories, f.category_id) && known(sources, f.account_id))
          .map((f) => ({
              category: f.category_id,
              concept: f.concept_id ?? '',
              account: f.account_id,
              label: `${props.options.concepts.find((c) => c.id === f.concept_id)?.name ?? labelOf(categories, f.category_id)} · ${labelOf(sources, f.account_id)}`,
          }));
type Frequent = (typeof frequent)[number];
const isPicked = (f: Frequent) =>
    f.category === form.category && f.concept === form.concept && f.account === form.account;

async function pick(f: Frequent) {
    form.category = f.category;
    form.account = f.account;
    if (categories.findIndex((c) => c.value === f.category) > 4) showAll.value = true;
    await nextTick(); // changing the category clears its detail first
    form.concept = f.concept;
    if (!amount.value) amountField.value?.focus();
}

const simple = (text: string) => text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().trim();
const notes = computed(() => {
    const typed = simple(form.memo);
    return props.shortcuts.notes
        .filter((n) => n.category_id === form.category && simple(n.text).includes(typed) && simple(n.text) !== typed)
        .slice(0, 4);
});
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

function submit(event: Event) {
    form.another = (event as SubmitEvent).submitter?.id === 'another';
    // The next movement needs a new form and a new key, or it would count as the same one.
    const sent = send(original ? 'put' : 'post', original ? `${base}/movements/${original.id}` : `${base}/movements`, {
        preserveState: 'errors',
    });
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
                <div v-if="frequent.length" role="group" aria-labelledby="frequent" class="mt-6">
                    <p id="frequent" class="mb-2 font-extrabold">Lo de siempre</p>
                    <div class="flex flex-wrap gap-2">
                        <button
                            v-for="f in frequent"
                            :key="f.label"
                            type="button"
                            class="btn-chip"
                            :aria-pressed="isPicked(f)"
                            @click="pick(f)"
                        >
                            {{ f.label }}
                        </button>
                    </div>
                </div>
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
                <RecentDate v-model="form.date" :today="today" :error="form.errors.date" />
                <div v-if="showDetails" class="mt-6">
                    <TextField v-model="form.memo" label="Nota" maxlength="200" autofocus :error="form.errors.memo" />
                    <div
                        v-if="notes.length"
                        role="group"
                        aria-label="Notas que ya usaste"
                        class="mt-2 flex flex-wrap gap-2"
                    >
                        <button
                            v-for="n in notes"
                            :key="n.text"
                            type="button"
                            class="btn-chip"
                            @click="form.memo = n.text"
                        >
                            {{ n.text }}
                        </button>
                    </div>
                </div>
                <button v-else type="button" class="link mt-2" @click="showDetails = true">Añadir una nota</button>
                <SaveBar
                    :label="original ? 'Guardar corrección' : texts.save"
                    :processing="form.processing"
                    :error="failure || movementError"
                />
                <!-- After the main button, so Enter keeps saving just one. -->
                <button v-if="!original" id="another" class="btn-secondary mt-4 md:mt-2" :disabled="form.processing">
                    Guardar y agregar otro
                </button>
            </div>
        </form>
    </AppLayout>
</template>
