package mailchimp

import (
	"github.com/hanzoai/gochimp3"
)

type Mailchimp struct {
	AudienceId string
	API        *gochimp3.API
	List       *gochimp3.ListResponse
}

func New(apiKey, audienceId string) (*Mailchimp, error) {
	var err error

	// Initialize new Mailchimp object/struct
	obj := &Mailchimp{
		AudienceId: audienceId,
		API:        gochimp3.New(apiKey), // Create new Mailchimp API
	}

	// Get List
	obj.List, err = obj.API.GetList(obj.AudienceId, nil)
	if err != nil {
		return nil, err
	}

	return obj, nil
}

func (m *Mailchimp) MemberSubscribe(email string) error {
	// Set the Subscribe Request Body
	req := &gochimp3.MemberRequest{
		EmailAddress: email,
		Status:       "subscribed",
	}

	// Subscribe the email to the List
	if _, err := m.List.CreateMember(req); err != nil {
		return err
	}

	return nil
}

func (m *Mailchimp) MemberUnsubscribe(email string) error {
	// Set the Unsubscribe Request Body
	req := &gochimp3.BatchSubscribeMembersRequest{
		Members: []gochimp3.MemberRequest{
			{
				EmailAddress: email,
				Status:       "unsubscribed",
			},
		},
		UpdateExisting: true,
	}

	// Unsubscribe the email in the List
	if _, err := m.List.BatchSubscribeMembers(req); err != nil {
		return err
	}

	return nil
}

func (m *Mailchimp) MemberBatchUnsubscribe(emails []string) error {
	// Set the Members that will be Unsubscribed
	var members []gochimp3.MemberRequest
	for _, email := range emails {
		members = append(members, gochimp3.MemberRequest{
			EmailAddress: email,
			Status:       "unsubscribed",
		})
	}

	// Set the Unsubscribe Request Body
	req := &gochimp3.BatchSubscribeMembersRequest{
		Members:        members,
		UpdateExisting: true,
	}

	// Unsubscribe the email in the List
	if _, err := m.List.BatchSubscribeMembers(req); err != nil {
		return err
	}

	return nil
}
