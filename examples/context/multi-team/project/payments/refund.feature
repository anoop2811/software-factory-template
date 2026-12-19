Feature: Refund settlement

  Scenario: The provider confirms settlement
    Given a refund with a provider settlement date
    When the payments API returns the settled refund
    Then settlement_date equals the date confirmed by the provider
