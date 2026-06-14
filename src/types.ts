// Shapes shared by the form and the API. They mirror the Go types in the
// eligibility package.

export type Option = { id: string; label: string };

export type Result = {
  id: string;
  name: string;
  amount: string;
  deadline: string;
  documents: string[];
  url: string;
  checkedOn: string;
  reasons: string[];
  checks: string[];
  conditions: string[];
  preferences: string[];
};

export type Results = {
  likely: Result[];
  check: Result[];
  notEligible: Result[];
};
