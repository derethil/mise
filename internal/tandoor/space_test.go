package tandoor

func (s *ClientSuite) TestSpacesCurrent() {
	s.response = map[string]any{"id": 1, "ai_enabled": true, "ai_default_provider_id": 3}

	space, err := s.client.Spaces.Current(s.T().Context())

	s.Require().NoError(err)
	s.Equal("/api/space/current/", s.lastPath)
	s.True(space.AIEnabled)
	s.Require().NotNil(space.AIDefaultProviderID)
	s.Equal(3, *space.AIDefaultProviderID)
}

func (s *ClientSuite) TestSpacesCurrentNestedDefaultProvider() {
	s.response = map[string]any{"id": 1, "ai_enabled": true, "ai_default_provider": map[string]any{"id": 3}}

	space, err := s.client.Spaces.Current(s.T().Context())

	s.Require().NoError(err)
	s.Require().NotNil(space.AIDefaultProviderID)
	s.Equal(3, *space.AIDefaultProviderID)
}
