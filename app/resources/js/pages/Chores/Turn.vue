<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { computed } from 'vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { effortLabel, turnNote } from '@/lib/chores';
import { shortDate } from '@/lib/dates';
import type { ChoreTurn, Member, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    me: string;
    turn: ChoreTurn;
    members: Member[];
    canManage: boolean;
    today: string;
}>();

const base = `/w/${props.workspace.id}`;
const url = `${base}/turns/${props.turn.id}`;
const t = computed(() => props.turn);
const open = computed(() => !t.value.done_by && !t.value.skipped);
const isMine = computed(() => t.value.member_id === props.me);
const canSkip = computed(() => isMine.value || !t.value.member_id || props.canManage);
const canReopen = computed(() => (t.value.skipped ? canSkip.value : t.value.done_by === props.me || props.canManage));
const canClaim = computed(() => !t.value.member_id && !props.canManage);
const others = computed(() =>
    props.members.filter((m) => m.id !== t.value.member_id).map((m) => ({ value: m.id, label: m.name })),
);
const canChoose = computed(() => (isMine.value || props.canManage) && others.value.length > 0 && !t.value.asked_id);

const status = useForm({ status: 'done' });
const assignment = useForm({ member: '' });
const problem = computed(() => (status.errors as Record<string, string>).turn ?? '');
const memberProblem = computed(
    () => assignment.errors.member ?? (assignment.errors as Record<string, string>).turn ?? undefined,
);

function set(value: 'done' | 'skipped' | 'open') {
    status.status = value;
    status.put(url);
}

function assign(member: string) {
    assignment.member = member;
    assignment.post(`${url}/assignment`);
}
</script>

<template>
    <AppLayout :title="turn.name" :workspace="workspace" section="chores" :back="`${base}/chores`">
        <template #hero>
            <p class="mt-2 font-semibold">
                <template v-if="turn.done_by"
                    >{{ turn.done_by === me ? 'La hiciste tú' : `La hizo ${turn.done_name}` }} ·
                    {{ shortDate(turn.done_on!, today) }}</template
                >
                <template v-else-if="turn.skipped">Esta vez no se hace</template>
                <template v-else>{{ turnNote(turn, today, me) }}</template>
                · {{ effortLabel(turn.effort) }}
            </p>
        </template>

        <p v-if="problem" role="alert" class="pt-5 font-semibold text-out">{{ problem }}</p>
        <div v-if="open" class="columns">
            <div class="pt-6">
                <button type="button" class="btn-primary" :disabled="status.processing" @click="set('done')">
                    {{ isMine || !turn.member_id ? 'Ya la hice' : 'La hice yo' }}
                </button>
                <button
                    v-if="canClaim"
                    type="button"
                    class="btn-secondary mt-3"
                    :disabled="assignment.processing"
                    @click="assign(me)"
                >
                    Yo me encargo
                </button>
                <button
                    v-if="canSkip"
                    type="button"
                    class="link mt-2"
                    :disabled="status.processing"
                    @click="set('skipped')"
                >
                    Esta vez no se hace
                </button>
            </div>
            <div class="pt-6">
                <template v-if="turn.asked_id && isMine">
                    <p>Le pediste a {{ turn.asked }} que la haga. Mientras no acepte, te sigue tocando a ti.</p>
                    <button type="button" class="link" @click="router.delete(`${url}/assignment`)">
                        Ya no se lo pido
                    </button>
                </template>
                <form v-else-if="canChoose" class="grid gap-5" @submit.prevent="assign(assignment.member)">
                    <ChoiceGroup
                        v-model="assignment.member"
                        :label="isMine ? '¿No puedes? Pídeselo a alguien' : '¿A quién le toca?'"
                        :options="others"
                        :error="memberProblem"
                    />
                    <button class="btn-secondary" :disabled="assignment.processing || !assignment.member">
                        {{ isMine ? 'Pedir el favor' : 'Asignar' }}
                    </button>
                </form>
            </div>
        </div>
        <button
            v-else-if="canReopen"
            type="button"
            class="btn-secondary mt-6 max-w-[560px]"
            :disabled="status.processing"
            @click="set('open')"
        >
            Dejarla pendiente otra vez
        </button>
    </AppLayout>
</template>
