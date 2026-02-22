package k8s

import (
	"context"
	"fmt"
	"time"

	"github.com/go-playground/errors/v5"
	"github.com/sirupsen/logrus"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	types "k8s.io/apimachinery/pkg/types"
	k8s "k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

var clientset *k8s.Clientset

func init() {
	config, err := rest.InClusterConfig()
	if err != nil {
		logrus.Fatal(err)
	}
	clientset, err = k8s.NewForConfig(config)
	if err != nil {
		logrus.Fatal(err)
	}
}

func RestartDeployment(ctx context.Context, namespace string, deployment string) error {
	deploymentsClient := clientset.AppsV1().Deployments(namespace)
	data := fmt.Sprintf(`{"spec":{"template":{"metadata":{"annotations":{"kubectl.kubernetes.io/restartedAt":"%s"}}}}}`, time.Now().Format(time.RFC3339))
	_, err := deploymentsClient.Patch(ctx, deployment, types.StrategicMergePatchType, []byte(data), v1.PatchOptions{})
	if err != nil {
		return errors.Wrap(err, "failed to restart deployment")
	}
	return nil
}
