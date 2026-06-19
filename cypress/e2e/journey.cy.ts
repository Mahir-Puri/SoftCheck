// The whole journey against the running app and the real local API.
describe('checking eligibility', () => {
  it('walks through the form, shows grouped results and starts over', () => {
    cy.visit('/');
    cy.contains('Not affiliated with the University of Victoria');

    // An empty step cannot be skipped, and focus lands on the first problem.
    cy.contains('button', 'Next').click();
    cy.contains('Choose your faculty.').should('be.visible');
    cy.focused().should('have.attr', 'name', 'faculty');

    cy.get('#faculty').select('engineering_cs');
    cy.get('#program').select('software_engineering');
    cy.get('#year').select('2');
    cy.contains('button', 'Next').click();

    cy.contains('h2', 'Your standing').should('have.focus');
    cy.get('#gpa').select('5_5_to_6');
    cy.get('input[name="residency"][value="domestic"]').check();
    cy.get('input[name="enrolment"][value="full_time"]').check();
    cy.contains('button', 'Next').click();

    cy.get('input[name="financial_need"][value="yes"]').check();
    cy.get('input[name="max_student_loans"][value="yes"]').check();
    cy.intercept('POST', '/api/check').as('check');
    cy.contains('button', 'See results').click();

    cy.wait('@check').its('request.body.optional').should('deep.equal', {
      financial_need: true,
      max_student_loans: true,
    });
    cy.contains('h2', 'Your results').should('have.focus');

    cy.get('section[aria-labelledby="likely"]')
      .find('[data-award="engineers-geoscientists-victoria-bursary"]')
      .within(() => {
        cy.contains('June 1 or October 15');
        cy.contains('Online general bursary application');
        cy.contains('a', 'Official UVic page')
          .should('have.attr', 'href')
          .and('contain', 'https://www.uvic.ca/safa/');
      });
    cy.get('section[aria-labelledby="not-eligible"]')
      .find('[data-award="dorset-international-bursary"]')
      .contains('You need to be an international student.');
    cy.get('section[aria-labelledby="check"]')
      .find('[data-award="beer-knight-scholarship"]')
      .contains('born and raised in B.C.');

    cy.contains('button', 'Start over').click();
    cy.contains('h2', 'Your program');
    cy.get('#faculty').should('have.value', '');
  });
});
