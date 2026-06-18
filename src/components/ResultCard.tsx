import type { Result } from '../types';

/**
 * Draws a titled bullet list, or nothing when the list is empty, so cards
 * only show the headings they have something for.
 */
function Detail({ title, items }: { title: string; items: string[] }) {
  if (items.length === 0) {
    return null;
  }
  return (
    <>
      <h4>{title}</h4>
      <ul>
        {items.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
    </>
  );
}

/**
 * One award on the results screen: why it landed in its group, what to send,
 * when it is due and where the official page is.
 */
export default function ResultCard({ result }: { result: Result }) {
  return (
    <article className="card" data-award={result.id}>
      <h3>{result.name}</h3>
      <dl>
        <dt>Amount</dt>
        <dd>{result.amount || 'Not listed'}</dd>
        <dt>Deadline</dt>
        <dd>{result.deadline || 'Not listed'}</dd>
      </dl>
      <Detail title="Why not" items={result.reasons} />
      <Detail title="Check yourself" items={result.checks} />
      <Detail title="Documents" items={result.documents} />
      <Detail title="Also required" items={result.conditions} />
      <Detail title="Preference goes to" items={result.preferences} />
      <p>
        <a href={result.url} target="_blank" rel="noreferrer">
          Official UVic page
          <span className="visually-hidden"> for {result.name} (opens in a new tab)</span>
        </a>
      </p>
      <p className="hint">Details copied from that page on {result.checkedOn}.</p>
    </article>
  );
}
