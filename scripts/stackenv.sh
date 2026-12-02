# Prep the testing environment by creating the required testing resources and
# environment variables. This env is for theopenlab CI jobs, you might need
# to modify this according to your setup

DEVSTACK_PATH=${DEVSTACK_PATH:-/opt/stack/new/devstack}
pushd $DEVSTACK_PATH
source openrc admin admin
openstack flavor create m1.acctest --id 99 --ram 512 --disk 10 --vcpu 1 --ephemeral 10
openstack flavor create m1.resize --id 98 --ram 512 --disk 11 --vcpu 1 --ephemeral 10
openstack keypair create magnum

# dump some additional info
openstack extension list --network
openstack network service provider list

# create network flavor only once
_NET_FLAVOR=$(openstack network flavor list | grep -i super-router | head -n 1)
if [ -z "$_NET_FLAVOR" ]; then
  openstack network flavor profile create --description "User-defined router flavor profile" --enable --driver neutron.services.ovn_l3.service_providers.user_defined.UserDefined
  openstack network flavor create super-router --service-type L3_ROUTER_NAT --description "Super Router Flavor"
  openstack network flavor profile list
  openstack network flavor profile list --format value -c Driver -c ID
  openstack network flavor add profile super-router $(openstack network flavor profile list --format value -c ID | head -n 1)
fi

_NETWORK_ID=$(openstack network show private -c id -f value)
_SUBNET_ID=$(openstack subnet show private-subnet -c id -f value)
_EXTGW_ID=$(openstack network show public -c id -f value)
_NETFLAVOR_ID=$(openstack network flavor show super-router -c id -f value)
_DRAGENT_ID=$(openstack bgp dragent list -c id -f value)
_DRAGENT_HOST=$(openstack bgp dragent list -c host -f value)
_HYPERVISOR_HOSTNAME=$(openstack hypervisor list -f value -c "Hypervisor Hostname" | head -n 1)
_COMPUTE_HOST=$(openstack compute service list --service nova-compute -f value -c Host | head -n 1)
_IMAGE=$(openstack image list | grep -i cirros | head -n 1)
_IMAGE_ID=$(echo $_IMAGE | awk -F\| '{print $2}' | tr -d ' ')
_IMAGE_NAME=$(echo $_IMAGE | awk -F\| '{print $3}' | tr -d ' ')
_IMAGE_NAME=$(echo $_IMAGE | awk -F\| '{print $3}' | tr -d ' ')
_MAGNUM_IMAGE_ID=$(openstack image list --format value -c Name -c ID | grep -i ubuntu | cut -d ' ' -f 1 | head -n 1)
if [ -z "$_MAGNUM_IMAGE_ID" ]; then
        _MAGNUM_IMAGE_ID=$(openstack image list --format value -c Name -c ID | grep coreos | cut -d ' ' -f 1)
fi
if [ -z "$_MAGNUM_IMAGE_ID" ]; then
        _MAGNUM_IMAGE_ID=$(openstack image list --format value -c Name -c ID | grep -i atomic | cut -d ' ' -f 1)
fi

if [ -n "${OS_LB_ENVIRONMENT}" ]; then
        LB_FP_ID=`openstack loadbalancer flavorprofile create --provider amphora --flavor-data '{"loadbalancer_topology": "SINGLE"}' --name lb.acctest -f value -c id`
        openstack loadbalancer flavor create --name lb.acctest --flavorprofile $LB_FP_ID --description "Octavia flavor for acceptance tests" --enable
        echo export OS_LB_FLAVOR_NAME=lb.acctest >> openrc
fi

echo export OS_IMAGE_NAME="$_IMAGE_NAME" >> openrc
echo export OS_IMAGE_ID="$_IMAGE_ID" >> openrc
echo export OS_NETWORK_ID="$_NETWORK_ID" >> openrc
echo export OS_SUBNET_ID="$_SUBNET_ID" >> openrc
echo export OS_EXTGW_ID="$_EXTGW_ID" >> openrc
echo export OS_NETWORK_FLAVOR_ID="$_NETFLAVOR_ID" >> openrc
echo export OS_DRAGENT_ID="$_DRAGENT_ID" >> openrc
echo export OS_DRAGENT_HOST="$_DRAGENT_HOST" >> openrc
echo export OS_POOL_NAME="public" >> openrc
echo export OS_FLAVOR_ID=99 >> openrc
echo export OS_FLAVOR_NAME=m1.acctest >> openrc
echo export OS_FLAVOR_ID_RESIZE=98 >> openrc
echo export OS_DOMAIN_ID=default >> openrc
echo export OS_COMPUTE_HOST="$_COMPUTE_HOST" >> openrc
echo export OS_HYPERVISOR_HOSTNAME="$_HYPERVISOR_HOSTNAME" >> openrc
echo export OS_MAGNUM_IMAGE_ID="$_MAGNUM_IMAGE_ID" >> openrc
echo export OS_MAGNUM_IMAGE="$_MAGNUM_IMAGE_ID" >> openrc
echo export OS_MAGNUM_FLAVOR=99 >> openrc
echo export OS_MAGNUM_KEYPAIR=magnum >> openrc

source openrc $1 $1
popd
