import {
  catalog,
  programsFor,
  setField,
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
