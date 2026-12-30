<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import AmountField from '@/components/AmountField.vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import SaveBar from '@/components/SaveBar.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { formatMoney, parseMoney } from '@/lib/money';
import { editableAmount, useMoneyForm } from '@/lib/moneyForm';
import type { Account, Member, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    received: boolean;
    funds: Account[];
    accounts?: Account[];
    members?: Member[];
    personalId?: string;
    today: string;
    requestKey: string;
}>();

const base = `/w/${props.workspace.id}`;
const own = (list: Account[] = []) => list.filter((a) => !['credit', 'debt'].includes(a.subtype));
const sources = own(props.accounts).map((a) => ({ value: a.id, label: a.name }));
const funds = own(props.funds).map((a) => ({ value: a.id, label: a.name }));
const members = (props.members ?? []).map((m) => ({ value: m.id, label: m.name }));
const missing = computed(() => {
    if (!funds.length)
        return { text: 'El hogar todavía no tiene una cuenta para recibir dinero.', href: `${base}/accounts` };
    if (!props.received && !sources.length) {
        return { text: 'Primero agrega la cuenta de donde sale tu dinero.', href: `/w/${props.personalId}/accounts` };
    }
    return null;
});

const form = useForm({
    key: props.requestKey,
    received: props.received,
    member: '',
    amount: '',
    account: sources[0]?.value ?? '',
    fund: funds[0]?.value ?? '',
    date: props.today,
    memo: '',
});
const preset = parseMoney(new URLSearchParams(window.location.search).get('amount') ?? '');
const { amount, failure, send } = useMoneyForm(form, editableAmount(preset));
const amountField = ref<InstanceType<typeof AmountField>>();
const summary = computed(() => {
    const value = parseMoney(amount.value);
    const fund = funds.find((f) => f.value === form.fund)?.label;
    if (!value || !fund) return '';
    if (props.received) return `Entran ${formatMoney(value)} a ${fund}. No cambia el espacio personal de nadie.`;
    const source = sources.find((s) => s.value === form.account)?.label;
    return `Salen ${formatMoney(value)} de tu cuenta ${source} y entran a ${fund}. Tu familia no ve de qué cuenta salieron.`;
});

function submit() {
    if (!send('post', `${base}/contributions`)) amountField.value?.focus();
}
</script>

<template>
    <AppLayout
        :title="received ? 'Aportación recibida' : 'Aportar al hogar'"
        :workspace="workspace"
        section="plan"
        :back="`${base}/contributions`"
        focused
    >
        <template v-if="!missing" #hero>
            <AmountField
                ref="amountField"
                v-model="amount"
                form="contribution"
                :label="received ? '¿Cuánto te dieron?' : '¿Cuánto vas a aportar?'"
                :error="form.errors.amount"
            />
        </template>
        <div v-if="missing" class="max-w-[560px] pt-6">
            <p>{{ missing.text }}</p>
            <Link :href="missing.href" class="btn-primary mt-5">Ver cuentas</Link>
        </div>
        <form v-else id="contribution" class="columns" @submit.prevent="submit">
            <div>
                <template v-if="received">
                    <ChoiceGroup
                        v-model="form.member"
                        class="mt-6"
                        label="¿Quién aportó?"
                        :options="members"
                        :error="form.errors.member"
                    />
                    <p class="mt-3 text-[15px] text-muted">
                        Úsalo si la persona no lo registró desde su cuenta. Si ya lo hizo, no lo repitas.
                    </p>
                </template>
                <ChoiceGroup
                    v-else
                    v-model="form.account"
                    class="mt-6"
                    label="¿De cuál de tus cuentas sale?"
                    :options="sources"
                    :error="form.errors.account"
                />
                <ChoiceGroup
                    v-model="form.fund"
                    class="mt-6"
                    label="¿A dónde entra?"
                    :options="funds"
                    :error="received ? form.errors.account : undefined"
                />
            </div>
            <div class="mt-6 max-md:pb-6">
                <TextField
                    v-model="form.date"
                    label="Fecha"
                    type="date"
                    :max="today"
                    required
                    :error="form.errors.date"
                />
                <p v-if="summary" class="mt-5">{{ summary }}</p>
                <SaveBar
                    :label="received ? 'Registrar aportación' : 'Aportar'"
                    :processing="form.processing"
                    :error="failure"
                />
            </div>
        </form>
    </AppLayout>
</template>
