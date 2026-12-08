import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { Button } from '@/components/ui/button'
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

import { providerSchema, type ProviderValues } from '../lib/provider-schema'
import type { SSOForwardProvider } from '../types'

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

interface ProviderDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  provider: SSOForwardProvider | null
  onSubmit: (values: ProviderValues) => void
  submitting: boolean
}

export function ProviderDialog(props: ProviderDialogProps) {
  const { t } = useTranslation()
  const form = useForm<ProviderValues>({
    resolver: zodResolver(providerSchema),
    defaultValues: emptyProvider,
  })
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

  useEffect(() => {
    if (props.open) form.reset(props.provider ?? emptyProvider)
  }, [form, props.open, props.provider])

  return (
    <Dialog
      open={props.open}
      onOpenChange={props.onOpenChange}
      title={
        props.provider
          ? t('Edit SSO Forward Provider')
          : t('Add SSO Forward Provider')
      }
      contentClassName='max-h-[90vh] sm:max-w-xl'
      contentHeight='auto'
      bodyClassName='space-y-4'
      footer={
        <Button
          type='submit'
          form='sso-forward-provider-form'
          disabled={props.submitting}
        >
          {t('Save')}
        </Button>
      }
    >
      <Form {...form}>
        <form
          id='sso-forward-provider-form'
          className='space-y-4'
          onSubmit={form.handleSubmit(props.onSubmit)}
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
        </form>
      </Form>
    </Dialog>
  )
}
