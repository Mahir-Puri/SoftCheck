import type { RefObject } from 'react';
import Button from './components/Button';
import ResultCard from './components/ResultCard';
import type { Result, Results } from './types';

type GroupProps = {
  id: string;
  title: string;
  results: Result[];
  emptyText: string;
};

/**
 * One of the three result groups, with its count and a note when it is empty.
 */
function Group({ id, title, results, emptyText }: GroupProps) {
  return (
    <section aria-labelledby={id}>
      <h3 className="group-title" id={id}>
        {title} ({results.length})
      </h3>
      {results.length === 0 && <p className="empty">{emptyText}</p>}
      {results.map((result) => (
        <ResultCard key={result.id} result={result} />
      ))}
    </section>
  );
}

type Props = {
  results: Results;
  headingRef: RefObject<HTMLHeadingElement | null>;
  onStartOver: () => void;
};

/**
 * The results screen. It shows the groups the API returned, most promising
 * first, and points to UVic's full search when nothing looks open.
 */
export default function ResultsView({ results, headingRef, onStartOver }: Props) {
  const nothingOpen = results.likely.length === 0 && results.check.length === 0;
  const total = results.likely.length + results.check.length + results.notEligible.length;

  return (
    <>
      <h2 ref={headingRef} tabIndex={-1}>
        Your results
      </h2>
      <p>
        These are estimates for {total} awards only. UVic decides who gets an award, so read the
        official page before you apply.
      </p>
      {nothingOpen && (
        <p className="notice">
          None of these awards look open to you from your answers. UVic has many more: search{' '}
          <a href="https://webfilters.uvic.ca/scholarships">scholarships</a> and{' '}
          <a href="https://webfilters.uvic.ca/bursaries">bursaries</a>.
        </p>
      )}
      <Button variant="secondary" onClick={onStartOver}>
        Start over
      </Button>

      <Group
        id="likely"
        title="Likely eligible"
        results={results.likely}
        emptyText="No awards are a clear match."
      />
      <Group
        id="check"
        title="Check yourself"
        results={results.check}
        emptyText="Nothing needs a closer look."
      />
      <Group
        id="not-eligible"
        title="Not eligible"
        results={results.notEligible}
        emptyText="Your answers did not rule out any award."
      />

      <Button variant="secondary" onClick={onStartOver}>
        Start over
      </Button>
    </>
  );
}
