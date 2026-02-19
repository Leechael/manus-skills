Feature: Task management
  As a user
  I want to manage tasks via CLI
  So that I can automate task operations

  Scenario: List tasks
    Given I have a valid API key
    When I run "manus-cli task list"
    Then the exit code should be 0
    And the output should list tasks

  Scenario: Create a task
    Given I have a valid API key
    When I run "manus-cli task create --prompt 'Hello'"
    Then the exit code should be 0
    And the output should contain a task ID
