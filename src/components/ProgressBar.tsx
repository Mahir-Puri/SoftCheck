type Props = {
  current: number;
  total: number;
};

/**
 * Shows how far through the form the student is, as text and as a bar.
 */
export default function ProgressBar({ current, total }: Props) {
  const text = `Step ${current} of ${total}`;
  return (
    <div className="progress">
      <p>{text}</p>
      <progress aria-label={text} value={current} max={total} />
    </div>
  );
}
