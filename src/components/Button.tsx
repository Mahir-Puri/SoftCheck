import type { ButtonHTMLAttributes } from 'react';

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: 'primary' | 'secondary';
};

/**
 * The app's button. It defaults to type="button" so that only the buttons
 * marked as submit can send a form.
 */
export default function Button({ variant = 'primary', type = 'button', ...rest }: Props) {
  return <button type={type} className={`button button-${variant}`} {...rest} />;
}
