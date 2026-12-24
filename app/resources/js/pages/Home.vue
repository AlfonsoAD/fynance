<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { formatMoney } from '@/lib/money';
import type { Account, Member, Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace; accounts: Account[]; available: string; members?: Member[] }>();

const isFamily = computed(() => props.workspace.kind === 'family');
const canManage = computed(() => props.workspace.role !== 'member');
const liquid = computed(() => props.accounts.filter((a) => a.is_liquid));
const other = computed(() => props.accounts.filter((a) => !a.is_liquid));
const total = computed(() => formatMoney(props.available).split('.'));
</script>

<template>
    <AppLayout
        :title="isFamily ? 'Dinero del hogar' : 'Dinero disponible'"
        :workspace="workspace"
        section="home"
        compact
    >
        <template #hero>
            <div
                v-if="accounts.length"
                class="grid gap-x-14 gap-y-3.5 md:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)] md:items-end"
            >
                <p
                    class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,9vw,104px)]"
                >
                    {{ total[0] }}<small class="text-[0.5em] tracking-normal">.{{ total[1] }}</small>
                </p>
                <ul>
                    <li
                        v-for="account in liquid"
                        :key="account.id"
                        class="flex justify-between gap-4 border-t border-ink/30 py-1.5"
                    >
                        <span>{{ account.name }}</span
                        ><span class="tabular-nums">{{ formatMoney(account.balance) }}</span>
                    </li>
                </ul>
            </div>
            <p v-else class="mt-1 text-[30px] leading-tight font-extrabold md:text-[40px]">Aún no hay cuentas</p>
        </template>

        <div v-if="!accounts.length" class="max-w-[560px] pt-5">
            <template v-if="canManage">
                <p>Agrega dónde está {{ isFamily ? 'el dinero del hogar' : 'tu dinero' }} y cuánto hay hoy.</p>
                <Link :href="`/w/${workspace.id}/accounts`" class="btn-primary mt-5">Agregar la primera cuenta</Link>
            </template>
            <p v-else>Quien administra el hogar todavía no agrega el fondo.</p>
        </div>
        <div v-else class="columns pt-8">
            <section>
                <h2 class="section-title">{{ other.length ? 'Ahorro y tarjetas' : 'Tus cuentas' }}</h2>
                <ul>
                    <li v-for="account in other" :key="account.id" class="row">
                        <span class="font-semibold">{{ account.name }}</span>
                        <span class="amount"
                            >{{ account.subtype === 'credit' ? 'Debes ' : '' }}{{ formatMoney(account.balance) }}</span
                        >
                    </li>
                </ul>
                <Link :href="`/w/${workspace.id}/accounts`" class="link mt-2">Ver y administrar cuentas</Link>
            </section>
            <section v-if="members" class="mt-9 md:mt-0">
                <h2 class="section-title">Quiénes participan</h2>
                <ul>
                    <li v-for="member in members" :key="member.id" class="row font-semibold">{{ member.name }}</li>
                </ul>
                <Link :href="`/w/${workspace.id}/members`" class="link mt-2">Ver integrantes</Link>
            </section>
        </div>
    </AppLayout>
</template>
