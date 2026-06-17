import type { FormEvent, RefObject } from 'react';
import Button from './components/Button';
import Field from './components/Field';
import ProgressBar from './components/ProgressBar';
import RadioGroup from './components/RadioGroup';
import {
  catalog,
  programsFor,
  setField,
  setOptional,
  steps,
  type Draft,
  type FieldErrors,
  type OptionalChoice,
  type RequiredField,
} from './formLogic';

const optionalChoices = [
  { id: 'yes', label: 'Yes' },
  { id: 'no', label: 'No' },
  { id: 'skip', label: 'Skip' },
];

type Props = {
  draft: Draft;
  stepIndex: number;
  errors: FieldErrors;
  headingRef: RefObject<HTMLHeadingElement | null>;
  onChange: (draft: Draft) => void;
  onNext: () => void;
  onBack: () => void;
  onStartOver: () => void;
};

/**
 * Shows one step of the questions. The app owns the answers and the step
 * number; this component only reports what the student does.
 */
export default function QuestionForm(props: Props) {
  const { draft, stepIndex, errors, headingRef, onChange, onNext, onBack, onStartOver } = props;
  const isLastStep = stepIndex === steps.length - 1;

  /**
   * Stores one required answer in the app's copy of the form.
   */
  function change(field: RequiredField) {
    return (value: string) => onChange(setField(draft, field, value));
  }

  /**
   * Handles both the button and the Enter key without reloading the page.
   */
  function submit(event: FormEvent) {
    event.preventDefault();
    onNext();
  }

  return (
    <form onSubmit={submit} noValidate>
      <ProgressBar current={stepIndex + 1} total={steps.length} />
      <h2 ref={headingRef} tabIndex={-1}>
        {steps[stepIndex].title}
      </h2>

      {stepIndex === 0 && (
        <>
          <Field
            id="faculty"
            label="Faculty"
            value={draft.faculty}
            options={catalog.faculties}
            error={errors.faculty}
            onChange={change('faculty')}
          />
          <Field
            id="program"
            label="Program"
            hint={draft.faculty ? undefined : 'Choose a faculty first.'}
            value={draft.program}
            options={programsFor(draft.faculty)}
            disabled={!draft.faculty}
            error={errors.program}
            onChange={change('program')}
          />
          <Field
            id="year"
            label="Year of study"
            hint="If you are between years, choose the year you are about to start."
            value={draft.year}
            options={catalog.years}
            error={errors.year}
            onChange={change('year')}
          />
        </>
      )}

      {stepIndex === 1 && (
        <>
          <Field
            id="gpa"
            label="GPA range"
            hint="UVic grades on a 9-point scale."
            value={draft.gpa}
            options={catalog.gpaRanges}
            error={errors.gpa}
            onChange={change('gpa')}
          />
          <RadioGroup
            name="residency"
            legend="Are you a domestic or international student?"
            options={catalog.residency}
            value={draft.residency}
            error={errors.residency}
            onChange={change('residency')}
          />
          <RadioGroup
            name="enrolment"
            legend="Are you studying full-time or part-time?"
            options={catalog.enrolment}
            value={draft.enrolment}
            error={errors.enrolment}
            onChange={change('enrolment')}
          />
        </>
      )}

      {isLastStep && (
        <>
          <p>
            Skip anything you like. Awards that depend on a skipped question show up under "Check
            yourself".
          </p>
          {catalog.optional.map((question) => (
            <RadioGroup
              key={question.id}
              name={question.id}
              legend={question.label}
              options={optionalChoices}
              value={draft.optional[question.id] ?? 'skip'}
              onChange={(choice) =>
                onChange(setOptional(draft, question.id, choice as OptionalChoice))
              }
            />
          ))}
        </>
      )}

      <div className="actions">
        <Button type="submit">{isLastStep ? 'See results' : 'Next'}</Button>
        {stepIndex > 0 && (
          <>
            <Button variant="secondary" onClick={onBack}>
              Back
            </Button>
            <Button variant="secondary" onClick={onStartOver}>
              Start over
            </Button>
          </>
        )}
      </div>
    </form>
  );
}
