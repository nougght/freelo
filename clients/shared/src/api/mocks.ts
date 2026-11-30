import { getAuthMock } from './generated/endpoints/auth/auth.msw';
import { getFreelanceProfilesMock } from './generated/endpoints/freelance-profiles/freelance-profiles.msw';
import { getUsersMock } from './generated/endpoints/users/users.msw';

export const handlers = [...getAuthMock(), ...getUsersMock(), ...getFreelanceProfilesMock()];
