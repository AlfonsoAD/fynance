<script setup lang="ts">
import { router, useForm, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Invitation, Member, SharedProps, Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace; members: Member[]; invitations: Invitation[]; canManage: boolean }>();

const page = usePage<SharedProps>();
const link = computed(() => (typeof page.flash.invitationUrl === 'string' ? page.flash.invitationUrl : null));
const roles = { owner: 'Administra el hogar', admin: 'Puede administrar', member: 'Participa' };
const roleOptions = [
    { value: 'member', label: 'Participar' },
    { value: 'admin', label: 'Administrar' },
];
const form = useForm({ email: '', role: 'member' });
const leaving = ref<Member>();
const dialog = ref<InstanceType<typeof ConfirmDialog>>();
const copied = ref(false);

const invite = () =>
    form.post(`/w/${props.workspace.id}/invitations`, {
        preserveScroll: true,
        onSuccess: () => {
            form.reset();
            copied.value = false;
        },
    });

function askRemove(member: Member) {
    leaving.value = member;
    dialog.value?.open();
}

const remove = () => router.delete(`/w/${props.workspace.id}/members/${leaving.value?.id}`);
const cancel = (id: string) => router.delete(`/w/${props.workspace.id}/invitations/${id}`, { preserveScroll: true });

async function copy() {
    if (!link.value || !navigator.clipboard) return;
    await navigator.clipboard.writeText(link.value);
    copied.value = true;
}
</script>

<template>
    <AppLayout title="Integrantes" :workspace="workspace" section="more" :back="`/w/${workspace.id}/more`">
        <div class="columns">
            <div class="pt-6">
                <ul>
                    <li v-for="member in members" :key="member.id" class="row">
                        <span>
                            <span class="block font-semibold"
                                >{{ member.name }}{{ member.user_id === page.props.user?.id ? ' (tú)' : '' }}</span
                            >
                            <span class="text-[15px] text-muted">{{ roles[member.role] }}</span>
                        </span>
                        <button
                            v-if="canManage && member.role !== 'owner'"
                            type="button"
                            class="link text-out"
                            @click="askRemove(member)"
                        >
                            Quitar
                        </button>
                    </li>
                </ul>
                <section v-if="invitations.length" class="pt-9">
                    <h2 class="section-title">Invitaciones pendientes</h2>
                    <ul>
                        <li v-for="invitation in invitations" :key="invitation.id" class="row">
                            <span class="min-w-0 wrap-anywhere">{{ invitation.email }}</span>
                            <button type="button" class="link" @click="cancel(invitation.id)">Cancelar</button>
                        </li>
                    </ul>
                </section>
            </div>
            <section v-if="canManage" class="pt-9 md:pt-6">
                <h2 class="section-title">Invitar a alguien</h2>
                <div v-if="link" role="status" class="mt-5 grid gap-3 bg-space p-4">
                    <p class="font-extrabold">Comparte este enlace solo con esa persona</p>
                    <input
                        class="field"
                        readonly
                        :value="link"
                        aria-label="Enlace de invitación"
                        @focus="($event.target as HTMLInputElement).select()"
                    />
                    <button type="button" class="link" @click="copy">{{ copied ? 'Copiado' : 'Copiar enlace' }}</button>
                    <p class="text-[15px]">Vence en 7 días y no se vuelve a mostrar.</p>
                </div>
                <form class="mt-5 grid gap-6" @submit.prevent="invite">
                    <TextField
                        v-model="form.email"
                        label="Su correo"
                        type="email"
                        autocomplete="off"
                        required
                        :error="form.errors.email"
                    />
                    <ChoiceGroup
                        v-model="form.role"
                        label="¿Qué podrá hacer?"
                        :options="roleOptions"
                        :error="form.errors.role"
                    />
                    <button class="btn-primary" :disabled="form.processing">
                        {{ form.processing ? 'Creando…' : 'Crear enlace' }}
                    </button>
                </form>
            </section>
        </div>
        <ConfirmDialog ref="dialog" :title="`¿Quitar a ${leaving?.name}?`" action="Sí, quitar" @confirm="remove">
            Dejará de ver el hogar. Lo que registró se conserva y su espacio personal no cambia.
        </ConfirmDialog>
    </AppLayout>
</template>
