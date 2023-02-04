package schema

import "time"

type loginTempTicketResponse struct {
	ticketInfo struct {
		ticket    string
		grantedAt time.Time
		expireAt  time.Time
	}
}

func (l loginTempTicketResponse) Ticket() string {
	return l.ticketInfo.ticket
}
func (l loginTempTicketResponse) GrantedAt() string {
	return l.ticketInfo.grantedAt.Format(time.RFC3339)
}
func (l loginTempTicketResponse) ExpireAt() string {
	return l.ticketInfo.expireAt.Format(time.RFC3339)
}
