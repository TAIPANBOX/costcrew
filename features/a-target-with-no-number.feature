Feature: A measure whose target has no number

  A direction such as "trending down" cannot be met or missed.

  # @test:TestAMeasureWithNoNumericTargetIsNeitherMetNorBelow
  # @test:TestTheKPIPageSaysNoNumericTargetWhereThereIsNone
  Scenario: It is neither met nor below
    Given a measure whose target states no number
    When the KPI page is read
    Then it is marked as having no numeric target
    And it is not counted among the measures meeting their target
