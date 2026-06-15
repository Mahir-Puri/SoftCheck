import catalog from '../eligibility/questions.json';
import type { Option } from './types';

export { catalog };

export type RequiredField = 'faculty' | 'program' | 'year' | 'gpa' | 'residency' | 'enrolment';
export type OptionalChoice = 'yes' | 'no' | 'skip';

export type Draft = Record<RequiredField, string> & {
  optional: Record<string, OptionalChoice>;
};

export type CheckRequest = Record<RequiredField, string> & {
  optional: Record<string, boolean>;
};

export type FieldErrors = Partial<Record<RequiredField, string>>;

export const steps: { title: string; fields: RequiredField[] }[] = [
  { title: 'Your program', fields: ['faculty', 'program', 'year'] },
  { title: 'Your standing', fields: ['gpa', 'residency', 'enrolment'] },
  { title: 'Optional questions', fields: [] },
];

const missingMessages: Record<RequiredField, string> = {
  faculty: 'Choose your faculty.',
  program: 'Choose your program.',
  year: 'Choose your year of study.',
  gpa: 'Choose your GPA range.',
  residency: 'Choose domestic or international.',
  enrolment: 'Choose full-time or part-time.',
};

/**
 * Returns a form with nothing filled in. The app uses it on first load and
 * again when the student starts over.
 */
export function emptyDraft(): Draft {
  return {
    faculty: '',
    program: '',
    year: '',
    gpa: '',
    residency: '',
    enrolment: '',
    optional: {},
  };
}

/**
 * Returns a copy of the form with one required answer changed. Changing the
 * faculty clears the program, because programs belong to a faculty.
 */
export function setField(draft: Draft, field: RequiredField, value: string): Draft {
  const next = { ...draft, [field]: value };
  if (field === 'faculty' && value !== draft.faculty) {
    next.program = '';
  }
  return next;
}

/**
 * Returns a copy of the form with one optional answer changed.
 */
export function setOptional(draft: Draft, question: string, choice: OptionalChoice): Draft {
  return { ...draft, optional: { ...draft.optional, [question]: choice } };
}

/**
 * Lists the programs to offer for a faculty. The list is empty until a
 * faculty has been chosen.
 */
export function programsFor(facultyId: string): Option[] {
  const faculty = catalog.faculties.find((candidate) => candidate.id === facultyId);
  return faculty ? faculty.programs : [];
}

/**
 * Returns a message for each unanswered question on one step. An empty
 * object means the student can move on.
 */
export function validateStep(draft: Draft, stepIndex: number): FieldErrors {
  const errors: FieldErrors = {};
  for (const field of steps[stepIndex].fields) {
    if (draft[field] === '') {
      errors[field] = missingMessages[field];
    }
  }
  return errors;
}

/**
 * Turns the finished form into the body for POST /api/check. Skipped
 * optional questions are left out, so the server treats them as unanswered.
 */
export function buildRequest(draft: Draft): CheckRequest {
  const optional: Record<string, boolean> = {};
  for (const [question, choice] of Object.entries(draft.optional)) {
    if (choice !== 'skip') {
      optional[question] = choice === 'yes';
    }
  }
  const { faculty, program, year, gpa, residency, enrolment } = draft;
  return { faculty, program, year, gpa, residency, enrolment, optional };
}
