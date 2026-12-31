package main

type boardCommand struct {
	Room   string `json:"room"`
	Action string `json:"action"`
	Color  int    `json:"color"`
	Points []int  `json:"points"`
}

func (o *office) draw(id int, cmd boardCommand) {
	o.mu.Lock()
	defer o.mu.Unlock()
	s := o.members[id]
	if s == nil || s.board == nil || s.grant == nil || s.grant.Room != cmd.Room {
		return
	}
	if !s.board.Apply(id, cmd.Action, cmd.Color, cmd.Points) {
		return
	}
	for _, peer := range s.group {
		select {
		case o.members[peer].changed <- struct{}{}:
		default:
		}
	}
}
