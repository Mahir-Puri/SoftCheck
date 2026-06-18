import { useEffect, useRef, useState } from 'react';
import { checkEligibility } from './api';
import Button from './components/Button';
import {
  buildRequest,
  emptyDraft,
  steps,
  validateStep,
  type Draft,
  type FieldErrors,
} from './formLogic';
import QuestionForm from './QuestionForm';
import ResultsView from './ResultsView';
import type { Results } from './types';

type View =
  | { name: 'form' }
  | { name: 'loading' }
  | { name: 'error'; message: string }
  | { name: 'results'; results: Results };

/**
 * Owns the answers, the current step and which screen is showing. Answers live
 * only in memory and are gone when the page is closed or reloaded.
 */
export default function App() {
  const [draft, setDraft] = useState<Draft>(emptyDraft);
  const [stepIndex, setStepIndex] = useState(0);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [view, setView] = useState<View>({ name: 'form' });
  const headingRef = useRef<HTMLHeadingElement>(null);
  const screen = `${view.name}-${stepIndex}`;
  const previousScreen = useRef(screen);
  // Bumped on every submit and reset, so a late reply cannot replace a newer screen.
  const requestNumber = useRef(0);

  // Move focus to the new heading when the screen changes, but not on first load.
  useEffect(() => {
    if (previousScreen.current !== screen) {
      previousScreen.current = screen;
      headingRef.current?.focus();
    }
  }, [screen]);

  /**
   * Keeps the new answers and drops error messages for questions that now
   * have an answer.
   */
  function changeDraft(next: Draft) {
    setDraft(next);
    const stillMissing = validateStep(next, stepIndex);
    const remaining: FieldErrors = {};
    for (const field of steps[stepIndex].fields) {
      if (errors[field] && stillMissing[field]) {
        remaining[field] = errors[field];
      }
    }
    setErrors(remaining);
  }

  /**
   * Sends the finished form and shows either the results or what went wrong.
   */
  async function submit() {
    const thisRequest = ++requestNumber.current;
    setView({ name: 'loading' });
    try {
      const results = await checkEligibility(buildRequest(draft));
      if (thisRequest === requestNumber.current) {
        setView({ name: 'results', results });
      }
    } catch (error) {
      if (thisRequest === requestNumber.current) {
        const message = error instanceof Error ? error.message : 'Something went wrong.';
        setView({ name: 'error', message });
      }
    }
  }

  /**
   * Moves to the next step if this one is complete, or submits from the last
   * step. Otherwise it shows the errors and focuses the first one.
   */
  function next() {
    const found = validateStep(draft, stepIndex);
    setErrors(found);
    const firstMissing = Object.keys(found)[0];
    if (firstMissing) {
      document.querySelector<HTMLElement>(`[name="${firstMissing}"]`)?.focus();
    } else if (stepIndex < steps.length - 1) {
      setStepIndex(stepIndex + 1);
    } else {
      void submit();
    }
  }

  /**
   * Returns to the previous step with the answers kept.
   */
  function back() {
    setErrors({});
    setStepIndex(stepIndex - 1);
  }

  /**
   * Clears every answer and returns to the first step.
   */
  function startOver() {
    requestNumber.current += 1;
    setDraft(emptyDraft());
    setStepIndex(0);
    setErrors({});
    setView({ name: 'form' });
  }

  return (
    <div className="page">
      <header>
        <h1>SoftCheck</h1>
        <p>See which UVic scholarships and bursaries you might be eligible for before you apply.</p>
        <p className="notice">
          Unofficial. Not affiliated with the University of Victoria. Results are estimates.
        </p>
      </header>

      <main>
        {view.name === 'form' && (
          <QuestionForm
            draft={draft}
            stepIndex={stepIndex}
            errors={errors}
            headingRef={headingRef}
            onChange={changeDraft}
            onNext={next}
            onBack={back}
            onStartOver={startOver}
          />
        )}
        {view.name === 'loading' && (
          <>
            <h2 ref={headingRef} tabIndex={-1}>
              Checking
            </h2>
            <p role="status">Comparing your answers with the award rules...</p>
            <Button variant="secondary" onClick={startOver}>
              Start over
            </Button>
          </>
        )}
        {view.name === 'error' && (
          <>
            <h2 ref={headingRef} tabIndex={-1}>
              Could not check
            </h2>
            <p className="error" role="alert">
              {view.message}
            </p>
            <div className="actions">
              <Button onClick={() => void submit()}>Try again</Button>
              <Button variant="secondary" onClick={startOver}>
                Start over
              </Button>
            </div>
          </>
        )}
        {view.name === 'results' && (
          <ResultsView results={view.results} headingRef={headingRef} onStartOver={startOver} />
        )}
      </main>

      <footer>
        <p>SoftCheck does not ask who you are, and does not save or log your answers.</p>
      </footer>
    </div>
  );
}
