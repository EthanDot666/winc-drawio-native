package main

import "math"

const sidebarHitRadius = 5.

func (s *Session) sidebarAt(q Pt) string {
	if s.NativeUI || q.Y < s.toolbarHeight() || q.Y >= s.LayoutH-footerH {
		return ""
	}
	l, r := s.panelWidths()
	if l > 0 && math.Abs(q.X-l) <= sidebarHitRadius {
		return "sidebar-left"
	}
	if r > 0 && math.Abs(q.X-(s.LayoutW-r)) <= sidebarHitRadius {
		return "sidebar-right"
	}
	return ""
}

func (s *Session) sidebarResizing() bool {
	return s.DragMode == "sidebar-left" || s.DragMode == "sidebar-right"
}

func (s *Session) resizeSidebar(q Pt) {
	l, r := s.panelWidths()
	if s.DragMode == "sidebar-left" && l > 0 {
		width := s.SidebarStartWidth + q.X - s.SidebarStartX
		s.LeftWidth = limit(width, minLeftPanel, math.Max(minLeftPanel, math.Min(maxSidePanel, s.LayoutW-r-minDrawingViewport)))
		s.scrollShapes(0)
	} else if s.DragMode == "sidebar-right" && r > 0 {
		width := s.SidebarStartWidth + s.SidebarStartX - q.X
		s.RightWidth = limit(width, minRightPanel, math.Max(minRightPanel, math.Min(maxSidePanel, s.LayoutW-l-minDrawingViewport)))
	}
}

func (s *Session) cancelSidebarResize() {
	if s.DragMode == "sidebar-left" {
		s.LeftWidth = s.SidebarOriginal
		s.scrollShapes(0)
	}
	if s.DragMode == "sidebar-right" {
		s.RightWidth = s.SidebarOriginal
	}
	s.DragMode = ""
}

// Divider events are exclusively layout operations. They do not enter graph
// hit-testing, drag history, XML changes, save versions, or document undo.
func (s *Session) sidebarEvent(e Event, q Pt) bool {
	if s.sidebarResizing() {
		switch e.Type {
		case "move":
			s.Pointer = q
			s.resizeSidebar(q)
		case "up":
			if e.Button == "left" || e.Button == "" {
				s.resizeSidebar(q)
				s.DragMode = ""
				s.Hover = s.sidebarAt(q)
			}
		case "cancel":
			s.cancelSidebarResize()
		case "key":
			if e.Key == "Escape" || e.Key == "Esc" || e.Key == "escape" {
				s.cancelSidebarResize()
			}
		}
		return true
	}
	if s.DragMode != "" {
		return false
	}
	side := s.sidebarAt(q)
	if side == "" {
		return false
	}
	if e.Type == "move" {
		s.Pointer = q
		s.Hover = side
		s.HoverCell = ""
		return true
	}
	if e.Type == "down" && e.Button == "left" {
		s.DragMode = side
		s.Hover = side
		s.HoverCell = ""
		s.SidebarStartX = q.X
		if side == "sidebar-left" {
			s.SidebarStartWidth = s.leftW()
			s.SidebarOriginal = s.LeftWidth
		} else {
			s.SidebarStartWidth = s.rightW()
			s.SidebarOriginal = s.RightWidth
		}
		return true
	}
	return false
}
