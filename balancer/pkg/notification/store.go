package notification

import (
	context "context"
	encodingjson "encoding/json"
	"fmt"
	"sync"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
)

type FilePayload struct {
	Notifications []Notification `json:"notifications"`
}

type Store struct {
	Client        kubernetes.Interface
	Namespace     string
	ConfigMapName string
	FileKey       string
	mu            sync.Mutex
}

func NewStore(client kubernetes.Interface, namespace, name, key string) *Store {
	return &Store{Client: client, Namespace: namespace, ConfigMapName: name, FileKey: key}
}

func (s *Store) Load(ctx context.Context) ([]Notification, error) {
	cm, err := s.Client.CoreV1().ConfigMaps(s.Namespace).Get(ctx, s.ConfigMapName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("get configmap %s: %w", s.ConfigMapName, err)
	}
	raw := cm.Data[s.FileKey]
	if raw == "" {
		return []Notification{}, nil
	}
	var payload FilePayload
	if err := encodingjson.Unmarshal([]byte(raw), &payload); err != nil {
		return nil, fmt.Errorf("unmarshal notifications: %w", err)
	}
	return payload.Notifications, nil
}

func (s *Store) Save(ctx context.Context, notifs []Notification) error {
	payload := FilePayload{Notifications: notifs}
	b, err := encodingjson.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal notifications: %w", err)
	}

	patch := []byte(fmt.Sprintf(`{"data":{%q:%q}}`, s.FileKey, escapeJSONString(string(b))))
	_, err = s.Client.CoreV1().ConfigMaps(s.Namespace).Patch(ctx, s.ConfigMapName, types.MergePatchType, patch, metav1.PatchOptions{})
	if err != nil {
		return fmt.Errorf("patch configmap %s: %w", s.ConfigMapName, err)
	}
	return nil
}

func escapeJSONString(s string) string {
	bs := make([]byte, 0, len(s)+16)
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch ch {
		case '\\':
			bs = append(bs, '\\', '\\')
		case '"':
			bs = append(bs, '\\', '"')
		case '\n':
			bs = append(bs, '\\', 'n')
		case '\r':
			bs = append(bs, '\\', 'r')
		case '\t':
			bs = append(bs, '\\', 't')
		default:
			bs = append(bs, ch)
		}
	}
	return string(bs)
}
