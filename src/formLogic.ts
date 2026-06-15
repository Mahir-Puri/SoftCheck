import catalog from '../eligibility/questions.json';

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
