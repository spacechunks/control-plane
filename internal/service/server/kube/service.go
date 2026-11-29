package kube

import (
	"context"
	"fmt"
	"io"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
)

type Service interface {
	// TailLogs returns a stream of log messages read from a container. The channel is closed once
	// the context is done or the container exists.
	TailLogs(ctx context.Context, podName string, containerName string) (io.ReadCloser, error)
	PodByLabels(ctx context.Context, l map[string]string) (*corev1.PodList, error)
	CreateJob(ctx context.Context, args CreateJobArgs) error
	CreateNodePortService(
		ctx context.Context,
		name string,
		labels map[string]string,
		port int32,
		selector map[string]string,
	) (*corev1.Service, error)
	DeleteJob(ctx context.Context, labels map[string]string) error
	DeleteNodePortService(ctx context.Context, labels map[string]string) error
}

var _ Service = (*Client)(nil)

type CreateJobArgs struct {
	Name                         string
	Image                        string
	Labels                       map[string]string
	ServiceAccountName           string
	MCMgmtToken                  string
	MCMgmtEndpoint               string
	ServerMonPlayerCheckInterval time.Duration
}

type Client struct {
	clientset           *kubernetes.Clientset
	namespace           string
	imagePullSecretName string
}

func NewClient(c *kubernetes.Clientset, namespace string, imagePullSecretName string) *Client {
	return &Client{
		clientset:           c,
		namespace:           namespace,
		imagePullSecretName: imagePullSecretName,
	}
}

func (c Client) CreateNodePortService(
	ctx context.Context,
	name string,
	labels map[string]string,
	port int32,
	selector map[string]string,
) (*corev1.Service, error) {
	svcs, err := c.clientset.CoreV1().Services(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: k8slabels.SelectorFromSet(labels).String(),
	})
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}

	// job already exists, do not insert new
	if len(svcs.Items) > 0 {
		return &svcs.Items[0], nil
	}

	svc := &corev1.Service{
		Name:   name,
		Labels: labels,
		Spec: corev1.ServiceSpec{
			Ports: []corev1.ServicePort{
				{
					Name: "mc",
					Port: port,
				},
			},
			Selector: selector,
			Type:     corev1.ServiceTypeNodePort,
		},
	}

	ret, err := c.clientset.CoreV1().Services(c.namespace).Create(ctx, svc, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("create: %w", err)
	}

	return ret, nil
}

func (c Client) TailLogs(ctx context.Context, podName string, containerName string) (io.ReadCloser, error) {
	req := c.clientset.CoreV1().Pods(c.namespace).GetLogs(podName, &corev1.PodLogOptions{
		Container: containerName,
		Follow:    true,
	})

	logs, err := req.Stream(ctx)
	if err != nil {
		return nil, err
	}

	return logs, err
}

func (c Client) PodByLabels(ctx context.Context, l map[string]string) (*corev1.PodList, error) {
	list, err := c.clientset.CoreV1().Pods(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: k8slabels.SelectorFromSet(l).String(),
	})
	if err != nil {
		return nil, err
	}

	return list, nil
}

func (c Client) CreateJob(ctx context.Context, args CreateJobArgs) error {
	jobs, err := c.clientset.BatchV1().Jobs(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: k8slabels.SelectorFromSet(args.Labels).String(),
	})
	if err != nil {
		return fmt.Errorf("list jobs: %w", err)
	}

	// job already exists, do not insert new
	if len(jobs.Items) > 0 {
		return nil
	}

	spec := &batchv1.Job{
		Name:      args.Name,
		Namespace: c.namespace,
		Labels:    args.Labels,
		Spec: batchv1.JobSpec{
			BackoffLimit: new(int32(0)),
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: args.Labels,
				},
				Spec: corev1.PodSpec{
					ServiceAccountName: args.ServiceAccountName,
					// we want to make sure that only the server mon container has
					// access to the service account token. the minecraft server
					// container must not have access.
					AutomountServiceAccountToken: new(false),
					ImagePullSecrets: []corev1.LocalObjectReference{
						{
							Name: c.imagePullSecretName,
						},
					},
					Containers: []corev1.Container{
						{
							Name:  "mc",
							Image: args.Image,
						},
						{
							Name:  "servermon",
							Image: "ghcr.io/spacechunks/servermon:0f7aac47da54c54eec4a33bb5d5fd56415423897",
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "sa-token",
									MountPath: "/var/run/secrets/kubernetes.io/serviceaccount",
									ReadOnly:  true,
								},
							},
							Env: []corev1.EnvVar{
								{
									Name:  "SERVERMON_MC_MGMT_TOKEN",
									Value: args.MCMgmtToken,
								},
								{
									Name:  "SERVERMON_MC_MGMT_ENDPOINT",
									Value: args.MCMgmtEndpoint,
								},
								{
									Name:  "SERVERMON_PLAYER_COUNT_CHECK_INTERVAL",
									Value: args.ServerMonPlayerCheckInterval.String(),
								},
								{
									Name: "POD_NAME",
									ValueFrom: &corev1.EnvVarSource{
										FieldRef: &corev1.ObjectFieldSelector{FieldPath: "metadata.name"},
									},
								},
								{
									Name: "POD_NAMESPACE",
									ValueFrom: &corev1.EnvVarSource{
										FieldRef: &corev1.ObjectFieldSelector{FieldPath: "metadata.namespace"},
									},
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "sa-token",
							Projected: &corev1.ProjectedVolumeSource{
								Sources: []corev1.VolumeProjection{
									{
										ServiceAccountToken: &corev1.ServiceAccountTokenProjection{
											Path: "token",
										},
									},
									{
										ConfigMap: &corev1.ConfigMapProjection{
											Name: "kube-root-ca.crt",
											Items: []corev1.KeyToPath{
												{
													Key:  "ca.crt",
													Path: "ca.crt",
												},
											},
										},
									},
								},
							},
						},
					},
					RestartPolicy: corev1.RestartPolicyNever,
				},
			},
			TTLSecondsAfterFinished: new(int32(60)),
		},
	}

	_, err = c.clientset.BatchV1().Jobs(c.namespace).Create(ctx, spec, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("create job: %w", err)
	}

	return nil
}

func (c Client) DeleteJob(ctx context.Context, labels map[string]string) error {
	jobs, err := c.clientset.BatchV1().Jobs(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: k8slabels.SelectorFromSet(labels).String(),
	})
	if err != nil {
		return fmt.Errorf("list jobs: %w", err)
	}

	if len(jobs.Items) == 0 {
		return nil
	}

	for _, j := range jobs.Items {
		if err := c.clientset.BatchV1().Jobs(c.namespace).Delete(ctx, j.Name, metav1.DeleteOptions{
			// make sure child pods of the job are being deleted as well
			PropagationPolicy: new(metav1.DeletePropagationBackground),
		}); err != nil {
			return fmt.Errorf("delete job %s: %w", j.Name, err)
		}
	}

	return nil
}

func (c Client) DeleteNodePortService(ctx context.Context, labels map[string]string) error {
	svcs, err := c.clientset.CoreV1().Services(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: k8slabels.SelectorFromSet(labels).String(),
	})
	if err != nil {
		return fmt.Errorf("list jobs: %w", err)
	}

	if len(svcs.Items) == 0 {
		return nil
	}

	for _, s := range svcs.Items {
		if err := c.clientset.CoreV1().Services(c.namespace).Delete(ctx, s.Name, metav1.DeleteOptions{}); err != nil {
			return fmt.Errorf("delete service %s: %w", s.Name, err)
		}
	}

	return nil
}
