<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import EditableRow from '@/components/EditableRow.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { formatMoney, parseMoney } from '@/lib/money';
import type { Account, Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace; accounts: Account[]; canManage: boolean; newId: string }>();

const types = [
    { value: 'bank', label: 'Banco' },
    { value: 'cash', label: 'Efectivo' },
    { value: 'savings', label: 'Ahorro' },
    { value: 'credit', label: 'Tarjeta de crédito' },
];
const typeLabel = (subtype: string) => types.find((t) => t.value === subtype)?.label ?? 'Deuda';
const amount = ref('');
const form = useForm({ id: props.newId, name: '', subtype: 'bank', balance: '' });
const isCredit = computed(() => form.subtype === 'credit');

function submit() {
    const balance = parseMoney(amount.value);
    if (balance === null) {
        form.setError('balance', 'Escribe cuánto hay. Por ejemplo: 250 o 1,250.50. Si no hay nada, escribe 0.');
        return;
    }
    form.balance = balance;
    form.post(`/w/${props.workspace.id}/accounts`, {
        preserveScroll: true,
        onSuccess: () => {
            form.reset();
            form.id = props.newId;
            amount.value = '';
        },
    });
}
</script>

<template>
    <AppLayout title="Cuentas" :workspace="workspace" section="more" :back="`/w/${workspace.id}/more`">
        <div class="columns">
            <section class="pt-6">
                <ul v-if="accounts.length">
                    <EditableRow
                        v-for="account in accounts"
                        :key="account.id"
                        :name="account.name"
                        :url="`/w/${workspace.id}/accounts/${account.id}`"
                        :can-manage="canManage"
                        archive-note="Dejará de aparecer en tus listas. Su historial se conserva."
                    >
                        <span class="text-right">
                            <span class="amount block"
                                >{{ account.subtype === 'credit' ? 'Debes ' : ''
                                }}{{ formatMoney(account.balance) }}</span
                            >
                            <Link
                                v-if="account.subtype === 'credit'"
                                :href="`/w/${workspace.id}/cards/${account.id}`"
                                class="text-[15px] font-semibold underline underline-offset-4"
                                >Ver tarjeta</Link
                            >
                            <span v-else class="text-[15px] text-muted">{{ typeLabel(account.subtype) }}</span>
                            <Link
                                v-if="canManage"
                                :href="`/w/${workspace.id}/accounts/${account.id}/check`"
                                class="ml-4 text-[15px] font-semibold underline underline-offset-4"
                                :aria-label="`Revisar saldo de ${account.name}`"
                                >Revisar</Link
                            >
                        </span>
                    </EditableRow>
                </ul>
                <p v-else>Aún no hay cuentas en este espacio.</p>
            </section>
            <section v-if="canManage" class="pt-9 md:pt-6">
                <h2 class="section-title">Agregar una cuenta</h2>
                <form class="mt-5 grid gap-6" @submit.prevent="submit">
                    <ChoiceGroup
                        v-model="form.subtype"
                        label="¿Qué tipo es?"
                        :options="types"
                        :error="form.errors.subtype"
                    />
                    <TextField
                        v-model="form.name"
                        label="Nombre corto"
                        maxlength="60"
                        required
                        placeholder="Nu, cartera, BBVA"
                        :error="form.errors.name"
                    />
                    <TextField
                        v-model="amount"
                        :label="isCredit ? '¿Cuánto debes hoy?' : '¿Cuánto hay hoy?'"
                        inputmode="decimal"
                        autocomplete="off"
                        required
                        placeholder="0.00"
                        hint="En pesos. Revísalo en tu banco o cuenta el efectivo."
                        :error="form.errors.balance"
                    />
                    <button class="btn-primary" :disabled="form.processing">
                        {{ form.processing ? 'Guardando…' : 'Agregar cuenta' }}
                    </button>
                </form>
            </section>
        </div>
    </AppLayout>
</template>
