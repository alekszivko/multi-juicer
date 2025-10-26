package notification

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/juice-shop/multi-juicer/balancer/pkg/bundle"
)

type Notification struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
	Team      string    `json:"team,omitempty"`
}

type NotificationStore interface {
	Load(ctx context.Context) ([]Notification, error)
	Save(ctx context.Context, notifs []Notification) error
}

type NotificationService struct {
	mu            sync.RWMutex
	notifications map[int]*Notification
	nextID        int
	store         NotificationStore
}

func NewNotificationService(b *bundle.Bundle) *NotificationService {
	store := NewStore(b.ClientSet, b.RuntimeEnvironment.Namespace, "admin-notifications",
		"admin-notifications.json")
	ns := &NotificationService{notifications: make(map[int]*Notification), nextID: 1, store: store}
	_ = ns.LoadFromStore(context.Background())
	return ns
}

func (ns *NotificationService) LoadFromStore(ctx context.Context) error {
	if ns.store == nil {
		return nil
	}
	notifs, err := ns.store.Load(ctx)
	if err != nil {
		return err
	}
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ns.notifications = make(map[int]*Notification, len(notifs))
	ns.nextID = 1
	for i := range notifs {
		n := notifs[i]
		ns.notifications[n.ID] = &n
		if n.ID >= ns.nextID {
			ns.nextID = n.ID + 1
		}
	}
	return nil
}

func (ns *NotificationService) SaveToStore(ctx context.Context) error {
	if ns.store == nil {
		return nil
	}
	list := ns.GetNotifications()
	return ns.store.Save(ctx, list)
}

func (ns *NotificationService) GetNotifications() []Notification {
	ns.mu.RLock()
	defer ns.mu.RUnlock()
	list := make([]Notification, 0, len(ns.notifications))
	for _, n := range ns.notifications {
		list = append(list, *n)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt.After(list[j].CreatedAt) })
	return list
}

func (ns *NotificationService) AddNotification(n Notification) Notification {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	if n.ID == 0 {
		n.ID = ns.nextID
		ns.nextID++
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now()
	}
	ns.notifications[n.ID] = &n
	return n
}

func (ns *NotificationService) AddAndPersist(ctx context.Context, n Notification) (Notification, error) {
	n2 := ns.AddNotification(n)
	if err := ns.SaveToStore(ctx); err != nil {
		return n2, err
	}
	return n2, nil
}

func (ns *NotificationService) RemoveNotification(id int) {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	delete(ns.notifications, id)
}

func (ns *NotificationService) UpdateNotification(id int, notification Notification) {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	if _, ok := ns.notifications[id]; ok {
		notification.ID = id
		ns.notifications[id] = &notification
	}
}
