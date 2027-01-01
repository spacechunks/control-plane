// Control-plane components for chunks.cloud. A Minecraft PaaS provider.
// Copyright (C) 2027  Yannic Bastian Rieger
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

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
	Name                                  string
	SupervisorImage                       string
	ServerImage                           string
	Labels                                map[string]string
	SupervisorEmptyServerTimeout          time.Duration
	SupervisorPlayerMonUnreachableTimeout time.Duration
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

	// right now, crio (and containerd) will not uncompress layers of OCI artifacts.
	// we spawn an init container that mounts the image volume and decompresses it.
	// additionally, it will move the uncompressed files in into the "root" volume.
	// the "root" volume is the server root that the supervisor will be pointed to.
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
					SecurityContext: &corev1.PodSecurityContext{
						// FIXME: remove once https://github.com/cri-o/cri-o/issues/10596 is fixed.
						AppArmorProfile: &corev1.AppArmorProfile{
							Type: corev1.AppArmorProfileTypeUnconfined,
						},
					},
					ImagePullSecrets: []corev1.LocalObjectReference{
						{
							Name: c.imagePullSecretName,
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "image",
							Image: &corev1.ImageVolumeSource{
								Reference:  args.ServerImage,
								PullPolicy: corev1.PullIfNotPresent,
							},
						},
						{
							Name:     "root",
							EmptyDir: &corev1.EmptyDirVolumeSource{},
						},
					},
					InitContainers: []corev1.Container{
						{
							Name:  "unpack-image",
							Image: "alpine:3.20",
							Command: []string{
								"sh",
								"-c",
								"apk add --no-cache tar zstd >/dev/null && tar --zstd -xf /image/*.tar.zst -C /opt/mc && cp /image/image-config.json /opt/mc/image-config.json", //nolint:lll
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "image",
									MountPath: "/image",
									ReadOnly:  true,
								},
								{
									Name:      "root",
									MountPath: "/opt/mc",
								},
							},
						},
					},
					Containers: []corev1.Container{
						{
							Name:  "supervisor",
							Image: args.SupervisorImage,
							Env: []corev1.EnvVar{
								{
									Name:  "SUPERVISOR_PLAYERMON_EMPTY_SERVER_TIMEOUT",
									Value: args.SupervisorEmptyServerTimeout.String(),
								},
								{
									Name:  "SUPERVISOR_SERVER_WORK_DIR",
									Value: "/opt/mc",
								},
								{
									Name:  "SUPERVISOR_PLAYERMON_ENDPOINT_UNREACHABLE_TIMEOUT",
									Value: args.SupervisorPlayerMonUnreachableTimeout.String(),
								},
								{
									Name:  "SUPERVISOR_SERVER_EXECUTABLE_PATH",
									Value: "/opt/mc/server.jar",
								},
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "root",
									MountPath: "/opt/mc",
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
