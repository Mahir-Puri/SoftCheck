import {
  buildRequest,
  catalog,
  emptyDraft,
  programsFor,
  setField,
  setOptional,
  steps,
  validateStep,
  type Draft,
} from './formLogic';

/**
 * Returns a form with every required question answered, for tests to adjust.
 */
function filledDraft(): Draft {
  return {
    faculty: 'science',
    program: 'biology',
    year: '3',
    gpa: '5_5_to_6',
    residency: 'domestic',
    enrolment: 'full_time',
    optional: {},
  };
}

describe('setField', () => {
  it('changes one answer without touching the original', () => {
    const draft = filledDraft();
    expect(setField(draft, 'year', '4').year).toBe('4');
    expect(draft.year).toBe('3');
  });

  it('clears the program when the faculty changes', () => {
    expect(setField(filledDraft(), 'faculty', 'humanities').program).toBe('');
  });

  it('keeps the program when the same faculty is chosen again', () => {
    expect(setField(filledDraft(), 'faculty', 'science').program).toBe('biology');
  });
});

describe('programsFor', () => {
  it('lists the programs of the chosen faculty', () => {
    const ids = programsFor('social_sciences').map((program) => program.id);
    expect(ids).toContain('political_science');
    expect(ids).not.toContain('biology');
  });

  it('is empty before a faculty is chosen', () => {
    expect(programsFor('')).toEqual([]);
  });

  it('offers at least one program for every faculty', () => {
    for (const faculty of catalog.faculties) {
      expect(programsFor(faculty.id).length).toBeGreaterThan(0);
    }
  });
});

describe('validateStep', () => {
  it.each([
    [0, ['faculty', 'program', 'year']],
    [1, ['gpa', 'residency', 'enrolment']],
    [2, []],
  ])('asks for the missing answers on step %i', (stepIndex, expected) => {
    expect(Object.keys(validateStep(emptyDraft(), stepIndex))).toEqual(expected);
  });

  it('passes every step once the required questions are answered', () => {
    steps.forEach((_, stepIndex) => {
      expect(validateStep(filledDraft(), stepIndex)).toEqual({});
    });
  });
});

describe('buildRequest', () => {
  it('sends yes and no as booleans and leaves out skipped questions', () => {
    let draft = filledDraft();
    draft = setOptional(draft, 'financial_need', 'yes');
    draft = setOptional(draft, 'woman', 'no');
    draft = setOptional(draft, 'bc_born_raised', 'skip');

    expect(buildRequest(draft).optional).toEqual({ financial_need: true, woman: false });
  });

  it('sends the required answers and nothing else', () => {
    expect(Object.keys(buildRequest(emptyDraft())).sort()).toEqual(
      ['enrolment', 'faculty', 'gpa', 'optional', 'program', 'residency', 'year'],
    );
  });
});
