package servermon

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// PodDeleter deletes a single pod. it exists so the kubernetes api
// dependency can be swapped out in tests.
type PodDeleter interface {
	DeletePod(ctx context.Context, namespace string, name string) error
}

type podDeleter struct {
	clientset kubernetes.Interface
}

func NewInClusterPodDeleter() (PodDeleter, error) {
	cfg, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("in cluster config: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("new clientset: %w", err)
	}

	return &podDeleter{clientset: clientset}, nil
}

func (d *podDeleter) DeletePod(ctx context.Context, namespace string, name string) error {
	if err := d.clientset.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{}); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("delete pod: %w", err)
	}

	return nil
}
