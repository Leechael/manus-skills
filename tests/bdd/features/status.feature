Feature: Status check
  As a user
  I want to check API connectivity
  So that I know my credentials are valid

  Scenario: Successful status check
    Given I have a valid API key
    When I run "manus-cli status"
    Then the exit code should be 0
    And the output should contain project information

  Scenario: Status check with invalid key
    Given I have an invalid API key
    When I run "manus-cli status"
    Then the exit code should be 2
