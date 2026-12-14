import { afterEach, describe, expect, it } from 'vitest'
import { cleanup, render, screen } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import { defineComponent, ref } from 'vue'
import CheckboxField from '@/components/form/CheckboxField.vue'
import ErrorSummary from '@/components/form/ErrorSummary.vue'
import RadioGroup from '@/components/form/RadioGroup.vue'
import SelectField from '@/components/form/SelectField.vue'
import TextField from '@/components/form/TextField.vue'

const options = [
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
]

function host(template: string, initial: unknown) {
  return defineComponent({
    components: { CheckboxField, RadioGroup, SelectField, TextField },
    setup: () => ({ value: ref(initial), options }),
    template: `<div>${template}<output>{{ value }}</output></div>`,
  })
}

describe('form components', () => {
  afterEach(cleanup)

  it('ties a text field to its label and keeps its value in step', async () => {
    render(host('<TextField v-model="value" label="Name" required type="email" />', ''))
    const input = screen.getByLabelText('Name') as HTMLInputElement

    expect(input.required).toBe(true)
    expect(input.type).toBe('email')
    await userEvent.type(input, 'Ada')
    expect(screen.getByRole('status').textContent).toBe('Ada')
  })

  it('gives every text field its own id', () => {
    render(
      host(
        '<TextField v-model="value" label="One" /><TextField v-model="value" label="Two" />',
        '',
      ),
    )
    expect(screen.getByLabelText('One').id).not.toBe(screen.getByLabelText('Two').id)
  })

  it('writes several lines, marks an optional field, and shows what is slotted under it', () => {
    render(
      host(
        '<TextField v-model="value" label="Notes" multiline optional-label="(optional)"><p>Hint</p></TextField>',
        'Hello',
      ),
    )
    const field = screen.getByLabelText(/Notes/) as HTMLTextAreaElement

    expect(field.tagName).toBe('TEXTAREA')
    expect(field.value).toBe('Hello')
    expect(screen.getByText('(optional)')).toBeTruthy()
    expect(screen.getByText('Hint')).toBeTruthy()
  })

  it('picks a value from a select field', async () => {
    render(host('<SelectField v-model="value" label="Theme" :options="options" />', 'light'))
    await userEvent.selectOptions(screen.getByLabelText('Theme'), 'dark')
    expect(screen.getByRole('status').textContent).toBe('dark')
  })

  it('ticks a checkbox field', async () => {
    render(host('<CheckboxField v-model="value" label="Enabled" />', false))
    await userEvent.click(screen.getByLabelText('Enabled'))
    expect(screen.getByRole('status').textContent).toBe('true')
  })

  it('groups radio buttons under their legend, one choice at a time', async () => {
    render(host('<RadioGroup v-model="value" legend="Theme" :options="options" />', 'light'))

    expect(screen.getByRole('group', { name: 'Theme' })).toBeTruthy()
    expect((screen.getByLabelText('Light') as HTMLInputElement).checked).toBe(true)
    await userEvent.click(screen.getByLabelText('Dark'))
    expect(screen.getByRole('status').textContent).toBe('dark')
    expect((screen.getByLabelText('Light') as HTMLInputElement).checked).toBe(false)
  })

  it('describes a text field with its hint, then marks it invalid with its error', async () => {
    const { rerender } = render(TextField, {
      props: { label: 'Email address', hint: 'We never share it.' },
    })
    const input = screen.getByLabelText('Email address')
    expect(input.getAttribute('aria-invalid')).toBeNull()
    expect(input.getAttribute('aria-describedby')).toBe(screen.getByText('We never share it.').id)

    await rerender({ label: 'Email address', hint: 'We never share it.', error: 'Enter it.' })
    expect(input.getAttribute('aria-invalid')).toBe('true')
    expect(input.getAttribute('aria-describedby')!.split(' ')).toEqual([
      screen.getByText('We never share it.').id,
      screen.getByText('Enter it.').id,
    ])
  })

  it('keeps a description given from outside next to its own', () => {
    render(TextField, { props: { label: 'Password', describedBy: 'rules', error: 'Too weak.' } })
    expect(screen.getByLabelText('Password').getAttribute('aria-describedby')).toBe(
      `rules ${screen.getByText('Too weak.').id}`,
    )
  })

  it('marks a select field invalid with its error', () => {
    render(SelectField, {
      props: { label: 'Theme', options, modelValue: 'light', error: 'Pick one.' },
    })
    const select = screen.getByLabelText('Theme')
    expect(select.getAttribute('aria-invalid')).toBe('true')
    expect(select.getAttribute('aria-describedby')).toBe(screen.getByText('Pick one.').id)
  })

  it('announces a list of errors, each leading to what needs fixing', async () => {
    const { emitted } = render(ErrorSummary, {
      props: {
        title: 'Fix 2 problems',
        errors: [
          { key: 'email', message: 'Enter your email address.' },
          { key: 'password', message: 'Enter your password.' },
        ],
      },
    })
    expect(screen.getByRole('alert', { name: 'Fix 2 problems' })).toBeTruthy()

    await userEvent.click(screen.getByRole('button', { name: 'Enter your password.' }))
    expect(emitted().pick).toEqual([['password']])
  })

  it('shows nothing while there is no error', () => {
    render(ErrorSummary, { props: { title: 'Fix', errors: [] } })
    expect(screen.queryByRole('alert')).toBeNull()
  })
})
