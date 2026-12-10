package Common

type FakeMessengerService struct{}

// New FakeMessengerService
func NewFakeMessengerService() FakeMessengerService {
	return FakeMessengerService{}
}

// Send message
func (s FakeMessengerService) SendMessage(message string) error {
	return nil
}
