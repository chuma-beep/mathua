package server

import (
	"encoding/json"
	"testing"

	"github.com/chuma-beep/mathua/internal/storage"
)

func TestDirectMessageEmailUsesIdentityAndHonorsOptOut(t *testing.T) {
	t.Setenv("SENDBYTE_API_KEY", "sb_test")
	t.Setenv("SENDBYTE_FROM", "Mathua <hello@mathua.com>")
	e := newAdminEnv(t)
	ns := e.store.(storage.NotificationStore)

	// Ada has a verified linked identity email and no verified students.email.
	if err := e.store.CreateIdentity("google", "google-direct-message", e.studentID, "ada.identity@example.com", true); err != nil {
		t.Fatalf("create verified identity: %v", err)
	}
	prefs, err := ns.GetNotificationPreferences(e.studentID)
	if err != nil {
		t.Fatalf("get default preferences: %v", err)
	}
	if !prefs.EmailEnabled {
		t.Fatal("email should be enabled by default")
	}

	body := `{"student_id":"` + e.studentID + `","subject":"Email check","body":"Welcome to Mathua Plus.","send_email":true}`
	if rec := e.do(t, "POST", "/api/admin/messages", e.adminTok, body); rec.Code != 200 {
		t.Fatalf("create direct message: %d %s", rec.Code, rec.Body.String())
	}
	deliveries, err := ns.ListStudentNotificationDeliveries(e.studentID, 50)
	if err != nil {
		t.Fatalf("list deliveries: %v", err)
	}
	emailDeliveries := 0
	for _, d := range deliveries {
		if d.Channel == storage.NotificationChannelEmail {
			emailDeliveries++
		}
	}
	if emailDeliveries != 1 {
		t.Fatalf("email deliveries = %d, want 1 queued through the verified identity", emailDeliveries)
	}

	// Opting out of email prevents the next direct message from queueing email.
	prefs.EmailEnabled = false
	if err := ns.UpsertNotificationPreferences(prefs); err != nil {
		t.Fatalf("disable email: %v", err)
	}
	body = `{"student_id":"` + e.studentID + `","subject":"Second message","body":"This one should stay in app.","send_email":true}`
	if rec := e.do(t, "POST", "/api/admin/messages", e.adminTok, body); rec.Code != 200 {
		t.Fatalf("create second direct message: %d %s", rec.Code, rec.Body.String())
	}
	deliveries, err = ns.ListStudentNotificationDeliveries(e.studentID, 50)
	if err != nil {
		t.Fatalf("list deliveries after opt-out: %v", err)
	}
	emailDeliveries = 0
	inAppDeliveries := 0
	for _, d := range deliveries {
		switch d.Channel {
		case storage.NotificationChannelEmail:
			emailDeliveries++
		case storage.NotificationChannelInApp:
			inAppDeliveries++
		}
	}
	if emailDeliveries != 1 {
		t.Fatalf("email deliveries after opt-out = %d, want no new email row", emailDeliveries)
	}
	if inAppDeliveries != 2 {
		t.Fatalf("in-app deliveries = %d, want 2", inAppDeliveries)
	}
}

func TestDirectMessagesEndToEnd(t *testing.T) {
	e := newAdminEnv(t)

	// Non-admin cannot access /api/admin/messages.
	if rec := e.do(t, "GET", "/api/admin/messages", e.studentTok, ""); rec.Code != 403 {
		t.Fatalf("expected 403 for learner on admin messages, got %d", rec.Code)
	}

	// Admin starts a thread with Ada.
	createRec := e.do(t, "POST", "/api/admin/messages", e.adminTok, `{"student_id":"`+e.studentID+`","subject":"Plus access granted","body":"Welcome to Mathua Plus. Reply here if you need anything.","send_email":true}`)
	if createRec.Code != 200 {
		t.Fatalf("create direct message: %d %s", createRec.Code, createRec.Body.String())
	}
	var created struct {
		Thread   directThreadJSON    `json:"thread"`
		Messages []directMessageJSON `json:"messages"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	if created.Thread.ID == "" || created.Thread.StudentUnread != 1 || len(created.Messages) != 1 {
		t.Fatalf("unexpected created thread: %+v", created)
	}

	// Learner receives an in-app notification pointing straight to /messages?id=...
	notifRec := e.do(t, "GET", "/api/notifications", e.studentTok, "")
	if notifRec.Code != 200 {
		t.Fatalf("list notifications: %d %s", notifRec.Code, notifRec.Body.String())
	}
	var notifRes struct {
		Notifications []struct {
			Kind string `json:"kind"`
			Href string `json:"href"`
		} `json:"notifications"`
	}
	if err := json.Unmarshal(notifRec.Body.Bytes(), &notifRes); err != nil {
		t.Fatalf("decode notifications: %v", err)
	}
	if len(notifRes.Notifications) == 0 || notifRes.Notifications[0].Kind != directNotifKind || notifRes.Notifications[0].Href != "/messages?id="+created.Thread.ID {
		t.Fatalf("expected direct_message notification, got %+v", notifRes.Notifications)
	}

	// Third learner cannot read or reply to Ada's thread (404).
	if rec := e.do(t, "GET", "/api/messages/"+created.Thread.ID, e.thirdTok, ""); rec.Code != 404 {
		t.Fatalf("expected 404 for third learner reading thread, got %d", rec.Code)
	}
	if rec := e.do(t, "POST", "/api/messages/"+created.Thread.ID+"/reply", e.thirdTok, `{"body":"snooping"}`); rec.Code != 404 {
		t.Fatalf("expected 404 for third learner replying, got %d", rec.Code)
	}

	// Ada lists her messages, reads the thread (clearing student_unread) and replies.
	listRec := e.do(t, "GET", "/api/messages", e.studentTok, "")
	if listRec.Code != 200 {
		t.Fatalf("learner list: %d %s", listRec.Code, listRec.Body.String())
	}
	var learnerList struct {
		Threads []directThreadJSON `json:"threads"`
		Unread  int                `json:"unread"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &learnerList); err != nil {
		t.Fatalf("decode learner list: %v", err)
	}
	if learnerList.Unread != 1 || len(learnerList.Threads) != 1 {
		t.Fatalf("unexpected learner list: %+v", learnerList)
	}

	readRec := e.do(t, "GET", "/api/messages/"+created.Thread.ID, e.studentTok, "")
	if readRec.Code != 200 {
		t.Fatalf("learner read: %d %s", readRec.Code, readRec.Body.String())
	}

	replyRec := e.do(t, "POST", "/api/messages/"+created.Thread.ID+"/reply", e.studentTok, `{"body":"Thank you! Everything works great."}`)
	if replyRec.Code != 200 {
		t.Fatalf("learner reply: %d %s", replyRec.Code, replyRec.Body.String())
	}

	// Admin sees 1 unread thread and replies back.
	adminListRec := e.do(t, "GET", "/api/admin/messages?status=open", e.adminTok, "")
	if adminListRec.Code != 200 {
		t.Fatalf("admin list: %d %s", adminListRec.Code, adminListRec.Body.String())
	}
	var adminList struct {
		Threads       []directThreadJSON `json:"threads"`
		UnreadThreads int                `json:"unread_threads"`
	}
	if err := json.Unmarshal(adminListRec.Body.Bytes(), &adminList); err != nil {
		t.Fatalf("decode admin list: %v", err)
	}
	if adminList.UnreadThreads != 1 || len(adminList.Threads) != 1 || adminList.Threads[0].AdminUnread != 1 {
		t.Fatalf("unexpected admin list: %+v", adminList)
	}

	adminReplyRec := e.do(t, "POST", "/api/admin/messages/"+created.Thread.ID+"/reply", e.adminTok, `{"body":"Glad to hear it!"}`)
	if adminReplyRec.Code != 200 {
		t.Fatalf("admin reply: %d %s", adminReplyRec.Code, adminReplyRec.Body.String())
	}

	// Admin closes thread; learner reply is then rejected with 409.
	closeRec := e.do(t, "PATCH", "/api/admin/messages/"+created.Thread.ID, e.adminTok, `{"status":"closed"}`)
	if closeRec.Code != 200 {
		t.Fatalf("close thread: %d %s", closeRec.Code, closeRec.Body.String())
	}
	if rec := e.do(t, "POST", "/api/messages/"+created.Thread.ID+"/reply", e.studentTok, `{"body":"One more thing"}`); rec.Code != 409 {
		t.Fatalf("expected 409 replying to closed thread, got %d %s", rec.Code, rec.Body.String())
	}

	// Audit trail recorded direct message actions on the learner entity.
	history, err := e.store.ListAdminAuditFor("user", e.studentID, 10)
	if err != nil {
		t.Fatalf("audit history: %v", err)
	}
	if len(history) < 3 {
		t.Fatalf("expected at least 3 audit events (create, reply, status), got %+v", history)
	}
}
