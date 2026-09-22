import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { StaticDataTable } from '@/components/data-table/static/static-data-table'
import { StaticRowActions } from '@/components/data-table/static/static-row-actions'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { handleServerError } from '@/lib/handle-server-error'

import { SettingsSection } from '../../components/settings-section'
import { deleteProvider, getProviders, saveProvider } from './api'
import {
  providerSchema,
  type ProviderValues,
  type SSOForwardProvider,
} from './types'

const emptyProvider: ProviderValues = {
  name: '',
  slug: '',
  icon: '',
  enabled: true,
  sso_forward_url: '',
  server: '',
  check_token_url: '',
  user_id_field: 'user_id',
  username_field: 'username',
  display_name_field: 'display_name',
  email_field: 'email',
  access_policy: '',
  access_denied_message: '',
}

const fields = [
  'name',
  'slug',
  'icon',
  'sso_forward_url',
  'server',
  'check_token_url',
  'user_id_field',
  'username_field',
  'display_name_field',
  'email_field',
  'access_policy',
  'access_denied_message',
] as const

export function SSOForwardSection() {
  const { t } = useTranslation()
  const labels: Record<(typeof fields)[number], string> = {
    name: t('Name'),
    slug: t('Slug'),
    icon: t('Icon'),
    sso_forward_url: t('SSO Forward URL'),
    server: t('Server'),
    check_token_url: t('Check Token URL'),
    user_id_field: t('User ID Field'),
    username_field: t('Username Field'),
    display_name_field: t('Display Name Field'),
    email_field: t('Email Field'),
    access_policy: t('Access Policy'),
    access_denied_message: t('Access Denied Message'),
  }
  const client = useQueryClient()
  const providers = useQuery({
    queryKey: ['sso-forward-providers'],
    queryFn: getProviders,
  })
  const [editing, setEditing] = useState<SSOForwardProvider | null>(null)
  const [open, setOpen] = useState(false)
  const [deleting, setDeleting] = useState<SSOForwardProvider | null>(null)
  const form = useForm<ProviderValues>({
    resolver: zodResolver(providerSchema),
    defaultValues: emptyProvider,
  })
  const refresh = () => {
    void client.invalidateQueries({ queryKey: ['sso-forward-providers'] })
    void client.invalidateQueries({ queryKey: ['status'] })
  }
  const save = useMutation({
    mutationFn: (values: ProviderValues) => saveProvider(values, editing?.id),
    onSuccess: () => {
      refresh()
      setOpen(false)
      toast.success(t('Provider saved successfully'))
    },
    onError: (error: unknown) =>
      handleServerError(error, t('Failed to save provider')),
  })
  const remove = useMutation({
    mutationFn: deleteProvider,
    onSuccess: () => {
      refresh()
      setDeleting(null)
      toast.success(t('Provider deleted successfully'))
    },
    onError: (error: unknown) =>
      handleServerError(error, t('Failed to delete provider')),
  })
  const showForm = (provider: SSOForwardProvider | null) => {
    setEditing(provider)
    form.reset(provider ?? emptyProvider)
    setOpen(true)
  }

  return (
    <SettingsSection title={t('SSO Forward Providers')}>
      <div className='flex items-center justify-between gap-3'>
        <p className='text-muted-foreground text-sm'>
          {t('Manage SSO Forward providers')}
        </p>
        <Button size='sm' onClick={() => showForm(null)}>
          <Plus className='mr-1.5 size-4' />
          {t('Add Provider')}
        </Button>
      </div>
      {providers.isError && (
        <p role='alert' className='text-destructive py-4'>
          {t('Failed to fetch SSO Forward providers')}
        </p>
      )}
      {providers.isLoading ? (
        <p className='py-8 text-center'>{t('Loading...')}</p>
      ) : (
        !providers.isError && (
          <StaticDataTable
            data={providers.data ?? []}
            getRowKey={(provider) => provider.id}
            emptyContent={t('No SSO Forward providers configured yet.')}
            columns={[
              {
                id: 'name',
                header: t('Name'),
                cell: (provider) => provider.name,
              },
              {
                id: 'slug',
                header: t('Slug'),
                cell: (provider) => provider.slug,
              },
              {
                id: 'enabled',
                header: t('Status'),
                cell: (provider) =>
                  provider.enabled ? t('Enabled') : t('Disabled'),
              },
              {
                id: 'actions',
                header: t('Actions'),
                cell: (provider) => (
                  <StaticRowActions
                    editLabel={t('Edit')}
                    deleteLabel={t('Delete')}
                    menuLabel={t('Open menu')}
                    onEdit={() => showForm(provider)}
                    onDelete={() => setDeleting(provider)}
                  />
                ),
              },
            ]}
          />
        )
      )}
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className='max-h-[90vh] overflow-y-auto sm:max-w-xl'>
          <DialogHeader>
            <DialogTitle>
              {editing
                ? t('Edit SSO Forward Provider')
                : t('Add SSO Forward Provider')}
            </DialogTitle>
          </DialogHeader>
          <Form {...form}>
            <form
              className='space-y-4'
              onSubmit={form.handleSubmit((values) => save.mutate(values))}
            >
              {fields.map((name) => (
                <FormField
                  key={name}
                  control={form.control}
                  name={name}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{labels[name]}</FormLabel>
                      <FormControl>
                        {name === 'access_policy' ||
                        name === 'access_denied_message' ? (
                          <Textarea {...field} />
                        ) : (
                          <Input {...field} />
                        )}
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              ))}
              <FormField
                control={form.control}
                name='enabled'
                render={({ field }) => (
                  <FormItem className='flex items-center gap-3'>
                    <FormLabel>{t('Enabled')}</FormLabel>
                    <FormControl>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </FormControl>
                  </FormItem>
                )}
              />
              <DialogFooter>
                <Button type='submit' disabled={save.isPending}>
                  {t('Save')}
                </Button>
              </DialogFooter>
            </form>
          </Form>
        </DialogContent>
      </Dialog>
      <ConfirmDialog
        open={!!deleting}
        onOpenChange={(next) => !next && setDeleting(null)}
        title={t('Delete Provider')}
        desc={t('Are you sure you want to delete "{{name}}"?', {
          name: deleting?.name ?? '',
        })}
        confirmText={t('Delete')}
        destructive
        isLoading={remove.isPending}
        handleConfirm={() => {
          if (deleting) void remove.mutateAsync(deleting.id)
        }}
      />
    </SettingsSection>
  )
}
